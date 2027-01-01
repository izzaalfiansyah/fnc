<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    title: string;
    actions?: Snippet;
  }

  let { title, actions }: Props = $props();
</script>

<div class="flex items-center flex-row justify-between gap-4">
  <div class="flex-1 min-w-0">
    <span class="text-xl font-semibold">{title}</span>
  </div>
  {@render actions?.()}
</div>
