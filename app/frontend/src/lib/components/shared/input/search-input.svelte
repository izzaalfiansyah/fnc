<script lang="ts">
  import type { ComponentProps } from "svelte";
  import * as InputGroup from "../../ui/input-group";
  import Input from "#lib/components/ui/input/input.svelte";
  import { SearchIcon } from "@lucide/svelte";

  type Props = ComponentProps<typeof Input>;
  const { ...props }: Props = $props();
</script>

<InputGroup.Root>
  <InputGroup.Addon>
    <SearchIcon class="size-4" />
  </InputGroup.Addon>
  <InputGroup.Input {...props} />
</InputGroup.Root>
