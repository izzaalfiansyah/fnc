<script lang="ts">
  import * as Sidebar from "#lib/components/ui/sidebar/index.js";
  import AppSidebar from "#lib/components/admin/layout/app-sidebar.svelte";
  import type { Snippet } from "svelte";

  interface Props {
    children: Snippet;
  }

  const { children }: Props = $props();
</script>

<Sidebar.Provider>
  <AppSidebar />
  <Sidebar.Inset>
    {@render children()}
  </Sidebar.Inset>
</Sidebar.Provider>
