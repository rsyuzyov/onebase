/* Переключатель тем OneBase: 8.5 / 8.3 (Такси) и светлая/тёмная.
 *
 * Скрипт подключается в <head> до CSS и сразу выставляет data-ob-theme и
 * data-ob-dark на <html>, чтобы страница не мигала чужой темой. Выбор хранится
 * в localStorage под ключом ob-ui-theme и общий для страниц одного origin
 * (лаунчер и конфигуратор делят origin; «Предприятие» — свой origin базы).
 * Новый код цветов — только через var(--ob-*) из theme.css. */
(function () {
    'use strict';
    var STORAGE_KEY = 'ob-ui-theme';
    var DEFAULT_THEME = 'v85-light';
    var THEMES = {
        'v85-light': { theme: 'v85', dark: false },
        'v85-dark': { theme: 'v85', dark: true },
        'taxi-light': { theme: 'taxi', dark: false },
        'taxi-dark': { theme: 'taxi', dark: true }
    };
    var SUN_PATH = 'M12 7a5 5 0 1 0 0 10 5 5 0 0 0 0-10zm0-5h1v3h-2V2zm0 17h1v3h-2v-3zM2 11h3v2H2v-2zm17 0h3v2h-3v-2zM4.9 5.6l1.4-1.4 2.1 2.1-1.4 1.4-2.1-2.1zm10.7 10.7 1.4-1.4 2.1 2.1-1.4 1.4-2.1-2.1zm3.5-10.7 2.1 2.1-1.4 1.4-2.1-2.1 1.4-1.4zM4.9 18.4l2.1-2.1 1.4 1.4-2.1 2.1-1.4-1.4z';
    var MOON_PATH = 'M20.5 14.2A8.5 8.5 0 0 1 9.8 3.5 8.5 8.5 0 1 0 20.5 14.2z';

    function normalizeTheme(value) {
        return THEMES[value] ? value : DEFAULT_THEME;
    }

    function readTheme() {
        try {
            return normalizeTheme(localStorage.getItem(STORAGE_KEY));
        } catch (err) {
            return DEFAULT_THEME;
        }
    }

    var current = readTheme();
    try {
        var requested = new URLSearchParams(location.search).get('ob-theme');
        if (requested && THEMES[requested]) current = requested;
    } catch (err) {}

    function apply(themeKey) {
        var spec = THEMES[normalizeTheme(themeKey)];
        var root = document.documentElement;
        root.setAttribute('data-ob-theme', spec.theme);
        root.setAttribute('data-ob-dark', spec.dark ? '1' : '0');
        root.style.colorScheme = spec.dark ? 'dark' : 'light';
    }

    function render() {
        var spec = THEMES[current];
        var switchers = document.querySelectorAll('[data-ob-theme-switcher]');
        for (var index = 0; index < switchers.length; index++) {
            var switcher = switchers[index];
            var themeButtons = switcher.querySelectorAll('[data-ob-theme-choice]');
            for (var buttonIndex = 0; buttonIndex < themeButtons.length; buttonIndex++) {
                var themeButton = themeButtons[buttonIndex];
                themeButton.setAttribute('aria-pressed', themeButton.getAttribute('data-ob-theme-choice') === spec.theme ? 'true' : 'false');
            }
            var darkButton = switcher.querySelector('[data-ob-dark-toggle]');
            if (darkButton) {
                darkButton.setAttribute('aria-pressed', spec.dark ? 'true' : 'false');
                var label = spec.dark
                    ? (switcher.getAttribute('data-label-light') || 'Светлая тема')
                    : (switcher.getAttribute('data-label-dark') || 'Тёмная тема');
                darkButton.setAttribute('title', label);
                darkButton.setAttribute('aria-label', label);
                var icon = darkButton.querySelector('svg path');
                if (icon) icon.setAttribute('d', spec.dark ? SUN_PATH : MOON_PATH);
            }
        }
    }

    function setTheme(themeKey, persist) {
        current = normalizeTheme(themeKey);
        apply(current);
        if (persist !== false) {
            try { localStorage.setItem(STORAGE_KEY, current); } catch (err) {}
        }
        render();
        try {
            document.dispatchEvent(new CustomEvent('ob-theme-change', { detail: { theme: THEMES[current].theme, dark: THEMES[current].dark } }));
        } catch (err) {}
    }

    function setChoice(theme, dark) {
        setTheme(theme + '-' + (dark ? 'dark' : 'light'));
    }

    function toggleDark() {
        setTheme(THEMES[current].theme + '-' + (THEMES[current].dark ? 'light' : 'dark'));
    }

    function buildSwitcher(switcher) {
        if (switcher.getAttribute('data-ob-theme-ready') === '1') {
            return;
        }
        switcher.setAttribute('data-ob-theme-ready', '1');
        switcher.className = 'ob-theme-switcher' + (switcher.className ? ' ' + switcher.className : '');
        switcher.setAttribute('role', 'group');
        switcher.setAttribute('aria-label', switcher.getAttribute('data-label-group') || 'Тема оформления');
        switcher.innerHTML =
            '<button type="button" data-ob-theme-choice="v85" title="8.5">8.5</button>' +
            '<button type="button" data-ob-theme-choice="taxi" title="8.3">8.3</button>' +
            '<span class="ob-theme-sep" aria-hidden="true"></span>' +
            '<button type="button" class="ob-theme-dark-toggle" data-ob-dark-toggle><svg viewBox="0 0 24 24" aria-hidden="true"><path d=""></path></svg></button>';
        var themeButtons = switcher.querySelectorAll('[data-ob-theme-choice]');
        for (var buttonIndex = 0; buttonIndex < themeButtons.length; buttonIndex++) {
            themeButtons[buttonIndex].addEventListener('click', function () {
                setChoice(this.getAttribute('data-ob-theme-choice'), THEMES[current].dark);
            });
        }
        var darkButton = switcher.querySelector('[data-ob-dark-toggle]');
        if (darkButton) {
            darkButton.addEventListener('click', toggleDark);
        }
    }

    function mountAll() {
        var switchers = document.querySelectorAll('[data-ob-theme-switcher]');
        for (var index = 0; index < switchers.length; index++) {
            buildSwitcher(switchers[index]);
        }
        render();
    }

    apply(current);

    window.addEventListener('storage', function (event) {
        if (event.key === STORAGE_KEY) {
            setTheme(readTheme(), false);
        }
    });

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', mountAll);
    } else {
        mountAll();
    }

    window.ObTheme = {
        get: function () { return current; },
        set: setTheme,
        setChoice: setChoice,
        toggleDark: toggleDark,
        mountAll: mountAll
    };
})();
