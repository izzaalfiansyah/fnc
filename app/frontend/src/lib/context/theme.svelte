<script module lang="ts">
  import { createContext } from "svelte";
  export type Theme = "light" | "dark";

  export interface ThemeContext {
    theme: Theme;
    setTheme: (val: Theme) => void;
    toggleTheme: () => void;
  }

  export const [getThemeContext, setThemeContext] =
    createContext<ThemeContext>();
</script>

<script lang="ts">
  import { THEME_KEY } from "#/core/constant/key";

  let ctx = $state<ThemeContext>({
    theme: "light",
    setTheme,
    toggleTheme,
  });

  function setTheme(val: Theme) {
    ctx.theme = val;

    localStorage.setItem(THEME_KEY, val);
    document.documentElement.classList.toggle("dark", ctx.theme == "dark");
  }

  function loadSavedTheme() {
    const savedTheme = localStorage.getItem(THEME_KEY);

    if (["dark", "light"].includes(savedTheme || "")) {
      setTheme(savedTheme as Theme);
    }
  }

  function toggleTheme() {
    const nextTheme = ctx.theme == "dark" ? "light" : "dark";
    setTheme(nextTheme);
  }

  setThemeContext(ctx);

  $effect(() => {
    loadSavedTheme();
  });

  const { children } = $props();
</script>

{@render children()}
