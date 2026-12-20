<script lang="ts">
  import { restoreStateCurrent, saveWindowState, StateFlags } from "@tauri-apps/plugin-window-state";
  import { onDestroy, onMount } from "svelte";
  import Title from "./agent_components/Title.svelte";

  onMount(async () => {
    await restoreStateCurrent(StateFlags.ALL);
  })

  onDestroy(async () => {
    await saveWindowState(StateFlags.ALL);
  })
</script>

<div>
  <Title></Title>
</div>