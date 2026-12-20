<script lang="ts">
  import { restoreStateCurrent, saveWindowState, StateFlags } from "@tauri-apps/plugin-window-state";
  import { onDestroy, onMount } from "svelte";


  onMount(async () => {
    await restoreStateCurrent(StateFlags.ALL);
  })

  onDestroy(async () => {
    await saveWindowState(StateFlags.ALL);
  })
</script>

<div>
  <h1>Agent</h1>
</div>