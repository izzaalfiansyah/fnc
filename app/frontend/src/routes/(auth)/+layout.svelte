<script lang="ts">
  import ThemeToggler from "#lib/components/shared/theme-toggler.svelte";
  import type { Snippet } from "svelte";

  interface Props {
    children: Snippet;
  }

  let { children }: Props = $props();
</script>

<div
  class="flex min-h-svh flex-col items-center justify-center gap-6 bg-background p-6 md:p-10"
>
  <div class="absolute top-3 right-3">
    <ThemeToggler />
  </div>
  {@render children()}
</div>
