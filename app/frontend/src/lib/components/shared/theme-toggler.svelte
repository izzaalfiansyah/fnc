<script lang="ts">
  import { type Theme, getThemeContext } from "#lib/context/theme.svelte";
  import { MoonIcon, SunIcon, type LucideIcon } from "@lucide/svelte";
  import Button from "../ui/button/button.svelte";

  const iconMapper: Record<Theme, LucideIcon> = {
    light: SunIcon,
    dark: MoonIcon,
  };

  let themeCtx = getThemeContext();
  let ThemeIcon = $derived(iconMapper[themeCtx.theme]);
</script>

<Button size="icon-sm" variant="ghost" onclick={themeCtx.toggleTheme}>
  <ThemeIcon class="size-4" />
</Button>
