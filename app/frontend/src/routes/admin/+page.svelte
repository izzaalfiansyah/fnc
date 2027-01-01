<script lang="ts">
  import AdminPanelHeader from "#lib/components/admin/panel/admin-panel-header.svelte";
  import AdminPanel from "#lib/components/admin/panel/admin-panel.svelte";
</script>

<AdminPanel breadcrumbs={[["Dashboard"]]}>
  <AdminPanelHeader title="Dashboard"></AdminPanelHeader>
  <div class="grid auto-rows-min gap-4 md:grid-cols-3">
    <div class="aspect-video rounded-xl bg-muted/50"></div>
    <div class="aspect-video rounded-xl bg-muted/50"></div>
    <div class="aspect-video rounded-xl bg-muted/50"></div>
  </div>
  <div class="min-h-screen flex-1 rounded-xl bg-muted/50 md:min-h-min"></div>
</AdminPanel>
