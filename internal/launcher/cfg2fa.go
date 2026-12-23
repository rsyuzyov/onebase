package launcher

// Второй фактор при входе в конфигуратор (план 84). Конфигуратор — самая
// привилегированная точка входа (правка метаданных, выгрузка базы), поэтому
// требование 2FA обязано действовать и здесь, иначе политика обходится сменой
// адреса в браузере.
//
// Первичная настройка 2FA здесь НЕ делается: она требует показать QR и
// резервные коды, и её место — режим Предприятия. Администратор без второго
// фактора, которому политика его предписывает, сначала включает 2FA в
// Предприятии и только затем входит в конфигуратор.

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/ivantit66/onebase/internal/auth"
)

// cfgChallengeCookie — кука с токеном незавершённого входа в конфигуратор.
const cfgChallengeCookie = "onebase_cfg_2fa"

var cfg2FATmpl = template.Must(template.New("cfg-2fa").Funcs(template.FuncMap{"t": tr}).Parse(`<!DOCTYPE html>
<html lang="{{.Lang}}">
<head><meta charset="utf-8"><title>{{t $.Lang "Конфигуратор — Вход"}}</title>
<script src="/vendor/theme/theme.js"></script>
<link rel="stylesheet" href="/vendor/theme/theme.css">
<link rel="stylesheet" href="/static/launcher.css"></head>
<body class="auth-page">
<div class="auth-theme"><div data-ob-theme-switcher data-label-dark="{{t $.Lang "Тёмная тема"}}" data-label-light="{{t $.Lang "Светлая тема"}}" data-label-group="{{t $.Lang "Тема оформления"}}"></div></div>
<div class="auth-card">
  <h2 class="auth-title">🔐 {{t $.Lang "Подтверждение входа"}}</h2>
  <div class="auth-sub">{{t $.Lang "Код из приложения-аутентификатора или резервный код"}} — {{.Login}}</div>
  {{if .Error}}<div class="err">{{.Error}}</div>{{end}}
  <form method="POST">
    <div class="auth-field">
      <label>{{t $.Lang "Код подтверждения"}}</label>
      <input class="auth-input" name="code" autofocus autocomplete="one-time-code" placeholder="123456">
    </div>
    <button class="auth-submit" type="submit">{{t $.Lang "Подтвердить"}}</button>
  </form>
  <a class="auth-back" href="/bases/{{.BaseID}}/configurator/login">← {{t $.Lang "Войти под другой учётной записью"}}</a>
</div>
</body></html>`))

// setCfgChallengeCookie кладёт токен незавершённого входа. Секретов кука не
// содержит: challenge живёт в памяти процесса и гаснет через минуты.
func setCfgChallengeCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     cfgChallengeCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearCfgChallengeCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cfgChallengeCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// beginCfgSecondFactor выдаёт challenge и показывает страницу ввода кода.
func (h *handler) beginCfgSecondFactor(w http.ResponseWriter, r *http.Request, baseID string, user *auth.User) {
	token, err := auth.DefaultChallenges().Issue(auth.Challenge{
		UserID:       user.ID,
		Login:        user.Login,
		Configurator: true,
		BaseID:       baseID,
	})
	if err != nil {
		http.Error(w, tr(resolveLang(r), "Внутренняя ошибка"), http.StatusInternalServerError)
		return
	}
	setCfgChallengeCookie(w, token)
	renderCfg2FA(w, r, baseID, user.Login, "", http.StatusOK)
}

func renderCfg2FA(w http.ResponseWriter, r *http.Request, baseID, login, errMsg string, code int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if code != http.StatusOK {
		w.WriteHeader(code)
	}
	renderTemplate(w, cfg2FATmpl, map[string]any{
		"Lang": resolveLang(r), "BaseID": baseID, "Login": login, "Error": errMsg,
	})
}

// cfg2FAPage — GET .../configurator/2fa: возврат на шаг подтверждения.
func (h *handler) cfg2FAPage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ch, _, ok := currentCfgChallenge(r, id)
	if !ok {
		http.Redirect(w, r, "/bases/"+id+"/configurator/login", http.StatusFound)
		return
	}
	renderCfg2FA(w, r, id, ch.Login, "", http.StatusOK)
}

// currentCfgChallenge достаёт незавершённый вход текущего браузера и проверяет,
// что он относится к этой базе: одна кука на лаунчер, баз в нём много.
func currentCfgChallenge(r *http.Request, baseID string) (auth.Challenge, string, bool) {
	cookie, err := r.Cookie(cfgChallengeCookie)
	if err != nil || cookie.Value == "" {
		return auth.Challenge{}, "", false
	}
	ch, ok := auth.DefaultChallenges().Get(cookie.Value)
	if !ok || !ch.Configurator || ch.BaseID != baseID {
		return auth.Challenge{}, "", false
	}
	return ch, cookie.Value, true
}

// cfg2FASubmit — POST .../configurator/2fa: проверка кода и выдача сессии
// конфигуратора.
func (h *handler) cfg2FASubmit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	lang := resolveLang(r)
	b, err := h.store.Get(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ch, token, ok := currentCfgChallenge(r, id)
	if !ok {
		clearCfgChallengeCookie(w)
		http.Redirect(w, r, "/bases/"+id+"/configurator/login", http.StatusFound)
		return
	}
	if failForm(w, r) {
		return
	}
	limiter := h.configuratorLoginLimiter()
	loginKey := auth.LoginKey(r, ch.Login)
	if allowed, retry := limiter.Allow(loginKey); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
		renderCfg2FA(w, r, id, ch.Login, tr(lang, "Слишком много попыток входа — повторите позже"), http.StatusTooManyRequests)
		return
	}

	db, err := getAuthDB(r.Context(), b)
	if err != nil {
		renderCfg2FA(w, r, id, ch.Login, tr(lang, "Ошибка подключения к БД")+": "+err.Error(), http.StatusInternalServerError)
		return
	}
	repo := auth.NewRepo(db)
	//nolint:gosec // G120: тело формы ограничивает failForm выше (parseFormLimited); gosec видит только это присваивание
	if err := repo.VerifySecondFactor(r.Context(), ch.UserID, r.FormValue("code"), time.Now()); err != nil {
		limiter.Fail(loginKey)
		if !auth.DefaultChallenges().Fail(token) {
			clearCfgChallengeCookie(w)
			http.Redirect(w, r, "/bases/"+id+"/configurator/login", http.StatusFound)
			return
		}
		renderCfg2FA(w, r, id, ch.Login, tr(lang, "Неверный код подтверждения"), http.StatusUnauthorized)
		return
	}
	limiter.Reset(loginKey)
	auth.DefaultChallenges().Delete(token)
	clearCfgChallengeCookie(w)

	sessionToken, err := repo.CreateSession(r.Context(), ch.UserID, auth.SessionMeta{
		Kind: auth.SessionKindConfigurator, IP: r.RemoteAddr, UserAgent: r.UserAgent(),
	})
	if errors.Is(err, auth.ErrAccountUnavailable) {
		// Учётную запись отключили, пока вводили код: этот вход закончен, а не
		// сломан. Challenge уже погашен — вход начинается с пароля.
		http.Redirect(w, r, "/bases/"+id+"/configurator/login", http.StatusFound)
		return
	}
	if err != nil {
		http.Error(w, tr(lang, "Внутренняя ошибка"), http.StatusInternalServerError)
		return
	}
	setConfiguratorSessionCookie(w, sessionToken)
	http.Redirect(w, r, "/bases/"+id+"/configurator", http.StatusFound)
}
