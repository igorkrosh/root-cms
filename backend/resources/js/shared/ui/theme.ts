import { useEffect, useState } from 'react';

/** The theme choice persisted in the browser; `system` follows the OS. */
export type Theme = 'light' | 'dark' | 'system';

const THEME_KEY = 'root-cms-theme';

function isTheme(value: string | null): value is Theme {
    return value === 'light' || value === 'dark' || value === 'system';
}

function resolved(theme: Theme): 'light' | 'dark' {
    if (theme === 'system') {
        return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
    }

    return theme;
}

/** Applies the theme to the document root; HeroUI reads both the class and data-theme. */
function apply(theme: Theme) {
    const mode = resolved(theme);
    const root = document.documentElement;
    root.classList.remove('light', 'dark');
    root.classList.add(mode);
    root.dataset.theme = mode;
}

function stored(): Theme {
    if (typeof window === 'undefined') {
        return 'system';
    }

    const value = window.localStorage.getItem(THEME_KEY);

    return isTheme(value) ? value : 'system';
}

/**
 * The panel's theme switch. The root view applies the stored value before the
 * first paint; a change is persisted and the OS preference is followed while
 * `system` is selected.
 */
export function useTheme() {
    const [theme, setThemeState] = useState<Theme>(stored);

    useEffect(() => {
        apply(theme);

        if (theme !== 'system') {
            return;
        }

        const media = window.matchMedia('(prefers-color-scheme: dark)');
        const listener = () => apply('system');
        media.addEventListener('change', listener);

        return () => media.removeEventListener('change', listener);
    }, [theme]);

    function setTheme(next: Theme) {
        window.localStorage.setItem(THEME_KEY, next);
        setThemeState(next);
    }

    return { theme, setTheme };
}
