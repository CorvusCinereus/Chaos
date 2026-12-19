<script lang="ts">
  import { getCurrentWindow } from "@tauri-apps/api/window";
  import { onMount } from "svelte";
  import Pet from "./Pet.svelte";
  import Agent from "./Agent.svelte";

  let windowLabel = $state("");

  onMount(() => {
    windowLabel = getCurrentWindow().label;
  });
</script>

<main class="container">
  {#if windowLabel === "main"}
    <Agent></Agent>
  {:else if windowLabel === "pet"}
    <Pet></Pet>
  {/if}
</main>