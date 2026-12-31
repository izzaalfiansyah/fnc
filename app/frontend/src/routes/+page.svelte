<script lang="ts">
  import { goto } from "$app/navigation";

  $effect(() => {
    goto("/login", { replace: true });
  });
</script>

<div></div>
