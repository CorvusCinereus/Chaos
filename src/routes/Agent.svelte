<script lang="ts">
  import { restoreStateCurrent, saveWindowState, StateFlags } from "@tauri-apps/plugin-window-state";
  import { onDestroy, onMount } from "svelte";
  import Title from "./agent_components/Title.svelte";
  import ControlPanel from "./agent_components/ControlPanel.svelte";
  import ChatPanel from "./agent_components/ChatPanel.svelte";
  import SettingPanel from "./agent_components/SettingPanel.svelte";

  let page = $state(0);
  let session = $state("");

  function onSetPage(v: number, sessionName: string | null) {
    page = v;
    session = sessionName??"";
  }

  onMount(async () => {
    await restoreStateCurrent(StateFlags.ALL);
  })

  onDestroy(async () => {
    await saveWindowState(StateFlags.ALL);
  })
</script>

<div class="col">
  <Title></Title>
  <div class="row">
    <ControlPanel setPage={onSetPage}></ControlPanel>
    <div></div>
    {#if page === 0}
      <ChatPanel session={session}></ChatPanel>
    {:else if page === 1}
      <SettingPanel></SettingPanel>
    {/if}
  </div>
</div>

<style>
  .col {
    display: flex;
    flex-direction: column;
  }
  .row {
    display: flex;
    flex-direction: row;
  }
</style>