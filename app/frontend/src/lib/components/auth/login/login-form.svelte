<script lang="ts">
  import { Button } from "#lib/components/ui/button/index.js";
  import {
    FieldGroup,
    Field,
    FieldLabel,
  } from "#lib/components/ui/field/index.js";
  import { Input } from "#lib/components/ui/input/index.js";
  import { cn, type WithElementRef } from "#lib/utils.js";
  import type { HTMLFormAttributes } from "svelte/elements";

  let {
    ref = $bindable(null),
    class: className,
    ...restProps
  }: WithElementRef<HTMLFormAttributes> = $props();

  const id = $props.id();
</script>

<form
  class={cn("flex flex-col gap-6", className)}
  bind:this={ref}
  {...restProps}
>
  <FieldGroup>
    <div class="flex flex-col items-center gap-1 text-center">
      <h1 class="text-2xl font-bold">Sign In</h1>
      <p class="text-sm text-balance text-muted-foreground">
        Masukkan email untuk masuk ke aplikasi
      </p>
    </div>
    <Field>
      <FieldLabel for="email-{id}">Email</FieldLabel>
      <Input
        id="email-{id}"
        type="email"
        placeholder="m@example.com"
        required
      />
    </Field>
    <Field>
      <div class="flex items-center">
        <FieldLabel for="password-{id}">Password</FieldLabel>
      </div>
      <Input id="password-{id}" type="password" placeholder="******" required />
    </Field>
    <Field>
      <Button type="submit">Login</Button>
    </Field>
  </FieldGroup>
</form>
