<script lang="ts">
  import {
    restoreStateCurrent,
    saveWindowState,
    StateFlags,
  } from "@tauri-apps/plugin-window-state";
  import { onDestroy, onMount } from "svelte";
  import Title from "./agent_components/Title.svelte";
  import ControlPanel from "./agent_components/ControlPanel.svelte";
  import ChatPanel from "./agent_components/ChatPanel.svelte";
  import SettingPanel from "./agent_components/SettingPanel.svelte";
  import type { Session } from "$lib/session";

  let { dark = false } = $props();

  let page = $state(0);
  let session = $state<Session | null>(null);

  function onSetPage(v: number, nextSession: Session | null = null) {
    page = v;
    session = nextSession;
  }

  onMount(async () => {
    await restoreStateCurrent(StateFlags.ALL);
  });

  onDestroy(async () => {
    await saveWindowState(StateFlags.ALL);
  });
</script>

<div class="col">
  <Title {dark}></Title>
  <div class="row">
    <ControlPanel setPage={onSetPage} {dark}></ControlPanel>
    {#if page === 0}
      <ChatPanel {session} {dark}></ChatPanel>
    {:else if page === 1}
      <SettingPanel {dark}></SettingPanel>
    {/if}
  </div>
</div>

<style>
  :global(html, body) {
    margin: 0;
    height: 100%;
    overflow: hidden;
  }
  .col {
    display: flex;
    flex-direction: column;
    height: 100vh;
  }
  .row {
    display: flex;
    flex-direction: row;
    flex: 1;
    min-height: 0;
  }
</style>
