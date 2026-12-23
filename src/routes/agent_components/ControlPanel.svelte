<script lang="ts">
  import { listen } from "@tauri-apps/api/event";
  import { onMount } from "svelte";
  import { NEW_SESSION_NAME, type Session } from "$lib/session";
  import { invoke } from "@tauri-apps/api/core";

  const {
    setPage,
    dark = false,
  }: {
    setPage: (page: number, session?: Session | null) => void;
    dark?: boolean;
  } = $props();
  let sessions: Session[] = $state([]);
  let menuOpen = $state(false);
  let renameSessionIndex = $state(-1);
  let newSessionName = $state("");
  let popupWindowOpen = $state(false);
  let menuPos = $state({ x: 0, y: 0 });
  let choosedSession: Session | null = $state(null);
  let targetSession: Session | null = $state(null);

  async function newSession() {
    let session = sessions[sessions.length - 1];
    if (!session || session.sessionName !== NEW_SESSION_NAME) {
      session = { sessionName: NEW_SESSION_NAME, sessionID: "" };
      sessions.push(session);
    }
    choosedSession = sessions[sessions.length - 1];
    setPage(0, session);
  }

  async function handleContextMenu(e: MouseEvent, target: Session) {
    e.preventDefault();
    e.stopPropagation();

    menuPos = { x: e.clientX + 10, y: e.clientY + 10 };
    menuOpen = true;
    targetSession = target;
  }

  function onMenuDelete() {
    if (targetSession) {
      const index = sessions.findIndex(
        (session) => session.sessionID === targetSession!.sessionID,
      );
      if (index !== -1) {
        sessions.splice(index, 1);
      }
    }
    targetSession = null;
    menuOpen = false;
    setPage(0);
  }

  function onMenuRename() {
    if (targetSession) {
      menuOpen = false;
      const index = sessions.findIndex((session) => session.sessionID === targetSession!.sessionID);
      if (index !== -1) {
        renameSessionIndex = index;
        popupWindowOpen = true;
      }
    }
    targetSession = null;
  }

  async function renameSession() {
    if (newSessionName) {
      if (sessions[renameSessionIndex].sessionID === "") {
        sessions[renameSessionIndex].sessionID = await invoke("generate_uuid");
      }
      sessions[renameSessionIndex].sessionName = newSessionName;
      newSessionName = "";
      renameSessionIndex = -1;
      popupWindowOpen = false;
    }
  }

  onMount(async () => {
    await listen<Session>("add-session", (e) => {
      const session = e.payload;
      const last = sessions[sessions.length - 1];
      if (last && last.sessionID === "") {
        sessions.pop();
      }
      sessions.push(session);
      choosedSession = sessions[sessions.length - 1];
      setPage(0, session);
    });
  });
</script>

<div class="col sidebar" class:dark>
  <div class="controls">
    <button class="btn primary" onclick={newSession}>新建会话</button>
    <button class="btn ghost" onclick={() => {choosedSession = null; setPage(1)}}>设置</button>
  </div>
  <div class="sessions">
    <span
      class="section-title"
      onmousedown={(e) => {
        e.preventDefault();
      }}
    >
      会话
    </span>
    <ul>
      {#each sessions as session (session.sessionID)}
        <li>
          <button
            class={session === choosedSession
              ? "btn session choosed"
              : "btn session"}
            onclick={() => {
              choosedSession = session;
              setPage(0, session);
            }}
            oncontextmenu={(e) => handleContextMenu(e, session)}
          >
            {session.sessionName}
          </button>
        </li>
      {:else}
        <div class="empty">
          <span
            class="empty-title"
            onmousedown={(e) => {
              e.preventDefault();
            }}
          >
            还没有会话
          </span>
          <span
            class="empty-desc"
            onmousedown={(e) => {
              e.preventDefault();
            }}
          >
            开启一个新会话即可在此查看
          </span>
        </div>
      {/each}
    </ul>
  </div>
</div>

{#if menuOpen}
  <div
    class="menu"
    class:dark
    style="position: fixed; top: {menuPos.y}px; left: {menuPos.x}px"
    onclick={(e) => {
      e.stopPropagation();
    }}
  >
    <button onclick={onMenuRename}>重命名</button>
    <button onclick={onMenuDelete}>删除</button>
  </div>
{/if}

{#if popupWindowOpen}
  <div class="popupwindow" class:dark>
    <span>重命名</span>
    <input type="text" placeholder="请输入新的会话名称" bind:value={newSessionName}>
    <div class="row">
      <button onclick={() => {newSessionName = ""; popupWindowOpen = false}}>取消</button>
      <button onclick={renameSession}>确定</button>
    </div>
  </div>
{/if}

<svelte:window
  onclick={() => {
    menuOpen = false;
    targetSession = null;
  }}
/>

<style>
  .sidebar,
  .menu,
  .popupwindow {
    /* DeepSeek Harness (dsh) 浅色主题 token */
    --dsw-alias-bg-base: #ffffff;
    --dsw-alias-bg-layer-1: #f6f6f6;
    --dsw-alias-bg-layer-2: #ececec;
    --dsw-alias-border-l1: #e5e7eb;
    --dsw-alias-border-l2: #d6d9de;
    --dsw-alias-label-primary: #151517;
    --dsw-alias-label-secondary: #5c5f66;
    --dsw-alias-label-tertiary: #8b8f96;
    --dsw-alias-interactive-bg-hover: rgba(21, 21, 23, 0.05);
    --dsw-alias-interactive-bg-active: rgba(21, 21, 23, 0.09);
    --dsw-alias-brand-primary: #4d6bfe;
    --dsw-alias-brand-primary-hover: #3f5be0;
    --dsw-alias-state-error-primary: #c84053;
    --dsw-alias-state-error-bg: rgba(200, 64, 83, 0.08);
    --dsw-focus-ring: rgba(77, 107, 254, 0.35);
    color-scheme: light;
  }

  .sidebar.dark,
  .menu.dark,
  .popupwindow.dark {
    /* DeepSeek Harness (dsh) 深色主题 token */
    --dsw-alias-bg-base: #151517;
    --dsw-alias-bg-layer-1: #232324;
    --dsw-alias-bg-layer-2: #2c2c2e;
    --dsw-alias-border-l1: #2e2e31;
    --dsw-alias-border-l2: #3f4045;
    --dsw-alias-label-primary: #f9fafb;
    --dsw-alias-label-secondary: #cfd3d6;
    --dsw-alias-label-tertiary: #8b8f96;
    --dsw-alias-interactive-bg-hover: rgba(255, 255, 255, 0.06);
    --dsw-alias-interactive-bg-active: rgba(255, 255, 255, 0.1);
    --dsw-alias-brand-primary: #4d6bfe;
    --dsw-alias-brand-primary-hover: #6781ff;
    --dsw-alias-state-error-primary: #e46876;
    --dsw-alias-state-error-bg: rgba(228, 104, 118, 0.1);
    --dsw-focus-ring: rgba(77, 107, 254, 0.45);
    color-scheme: dark;
  }

  .sidebar,
  .sidebar *,
  .menu,
  .menu *,
  .popupwindow,
  .popupwindow * {
    box-sizing: border-box;
  }

  .col {
    display: flex;
    flex-direction: column;
  }

  .sidebar {
    flex-shrink: 0;
    width: 240px;
    height: 100%;
    padding: 14px 10px;
    gap: 16px;
    background: var(--dsw-alias-bg-layer-1);
    color: var(--dsw-alias-label-primary);
    border-right: 1px solid var(--dsw-alias-border-l1);
    font-family:
      Inter,
      "Segoe UI",
      system-ui,
      -apple-system,
      "PingFang SC",
      "Microsoft YaHei",
      sans-serif;
    font-size: 14px;
    line-height: 1.4;
    user-select: none;
    -webkit-user-select: none;
    overflow: hidden;
  }

  .controls {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .sessions {
    display: flex;
    flex-direction: column;
    min-height: 0;
    flex: 1;
    gap: 8px;
    overflow: hidden;
  }

  .section-title {
    padding: 0 8px;
    color: var(--dsw-alias-label-tertiary);
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.04em;
  }

  ul {
    display: flex;
    flex-direction: column;
    gap: 2px;
    flex: 1;
    min-height: 0;
    margin: 0;
    padding: 0;
    list-style: none;
    overflow-y: auto;
  }

  li {
    display: flex;
  }

  .btn {
    width: 100%;
    height: 36px;
    padding: 0 10px;
    border: 1px solid transparent;
    border-radius: 10px;
    background: transparent;
    color: var(--dsw-alias-label-primary);
    font: inherit;
    font-size: 13px;
    font-weight: 500;
    line-height: 1;
    display: inline-flex;
    align-items: center;
    justify-content: flex-start;
    cursor: pointer;
    transition:
      background-color 0.16s ease,
      border-color 0.16s ease,
      color 0.16s ease,
      box-shadow 0.16s ease,
      transform 0.08s ease;
    -webkit-tap-highlight-color: transparent;
  }

  .btn:active {
    transform: scale(0.985);
  }

  .btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }

  .btn.primary {
    justify-content: center;
    background: var(--dsw-alias-brand-primary);
    color: #ffffff;
    font-weight: 600;
  }

  .btn.primary:hover {
    background: var(--dsw-alias-brand-primary-hover);
  }

  .btn.ghost {
    justify-content: center;
    color: var(--dsw-alias-label-secondary);
  }

  .btn.ghost:hover {
    background: var(--dsw-alias-interactive-bg-hover);
    color: var(--dsw-alias-label-primary);
  }

  .btn.session {
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    color: var(--dsw-alias-label-secondary);
  }

  .btn.session:hover {
    background: var(--dsw-alias-interactive-bg-hover);
    color: var(--dsw-alias-label-primary);
  }

  .btn.session:active {
    background: var(--dsw-alias-interactive-bg-active);
  }

  .btn.session.choosed {
    background: var(--dsw-alias-interactive-bg-active);
    color: var(--dsw-alias-brand-primary);
    font-weight: 600;
  }

  .btn.session.choosed:hover {
    background: var(--dsw-alias-interactive-bg-active);
    color: var(--dsw-alias-brand-primary);
  }

  .btn.session.choosed:active {
    background: var(--dsw-alias-interactive-bg-active);
  }

  .empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
    padding: 24px 12px;
    text-align: center;
  }

  .empty-title {
    color: var(--dsw-alias-label-secondary);
    font-size: 13px;
    font-weight: 600;
  }

  .empty-desc {
    color: var(--dsw-alias-label-tertiary);
    font-size: 12px;
    line-height: 1.5;
  }

  .menu {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 132px;
    padding: 4px;
    background: var(--dsw-alias-bg-base);
    color: var(--dsw-alias-label-primary);
    border: 1px solid var(--dsw-alias-border-l2);
    border-radius: 12px;
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
    font-family:
      Inter,
      "Segoe UI",
      system-ui,
      -apple-system,
      "PingFang SC",
      "Microsoft YaHei",
      sans-serif;
    font-size: 13px;
    user-select: none;
    -webkit-user-select: none;
    z-index: 100;
  }

  .menu button {
    height: 32px;
    padding: 0 10px;
    border: none;
    border-radius: 8px;
    background: transparent;
    color: var(--dsw-alias-label-primary);
    font: inherit;
    text-align: left;
    cursor: pointer;
    transition:
      background-color 0.16s ease,
      color 0.16s ease;
    -webkit-tap-highlight-color: transparent;
  }

  .menu button:hover {
    background: var(--dsw-alias-interactive-bg-hover);
  }

  .menu button:last-child {
    color: var(--dsw-alias-state-error-primary);
  }

  .menu button:last-child:hover {
    background: var(--dsw-alias-state-error-bg);
  }

  .menu button:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }

  .popupwindow {
    position: fixed;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    display: flex;
    flex-direction: column;
    gap: 12px;
    width: 320px;
    max-width: calc(100vw - 32px);
    padding: 20px;
    background: var(--dsw-alias-bg-base);
    color: var(--dsw-alias-label-primary);
    border: 1px solid var(--dsw-alias-border-l2);
    border-radius: 14px;
    box-shadow:
      0 16px 48px rgba(0, 0, 0, 0.2),
      0 0 0 100vmax rgba(0, 0, 0, 0.28);
    font-family:
      Inter,
      "Segoe UI",
      system-ui,
      -apple-system,
      "PingFang SC",
      "Microsoft YaHei",
      sans-serif;
    font-size: 14px;
    line-height: 1.4;
    user-select: none;
    -webkit-user-select: none;
    z-index: 200;
  }

  .popupwindow > span {
    font-size: 14px;
    font-weight: 600;
    color: var(--dsw-alias-label-primary);
  }

  .popupwindow input {
    width: 100%;
    height: 36px;
    padding: 0 12px;
    border: 1px solid var(--dsw-alias-border-l2);
    border-radius: 9px;
    background: var(--dsw-alias-bg-layer-1);
    color: var(--dsw-alias-label-primary);
    font: inherit;
    font-size: 13px;
    outline: none;
    user-select: text;
    -webkit-user-select: text;
    transition:
      border-color 0.16s ease,
      box-shadow 0.16s ease,
      background-color 0.16s ease;
  }

  .popupwindow input::placeholder {
    color: var(--dsw-alias-label-tertiary);
  }

  .popupwindow input:hover {
    border-color: var(--dsw-alias-label-tertiary);
  }

  .popupwindow input:focus {
    border-color: var(--dsw-alias-brand-primary);
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }

  .popupwindow .row {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 4px;
  }

  .popupwindow .row button {
    min-width: 72px;
    height: 34px;
    padding: 0 16px;
    border: 1px solid var(--dsw-alias-border-l2);
    border-radius: 9px;
    background: transparent;
    color: var(--dsw-alias-label-secondary);
    font: inherit;
    font-size: 13px;
    font-weight: 500;
    line-height: 1;
    cursor: pointer;
    transition:
      background-color 0.16s ease,
      border-color 0.16s ease,
      color 0.16s ease,
      box-shadow 0.16s ease,
      transform 0.08s ease;
    -webkit-tap-highlight-color: transparent;
  }

  .popupwindow .row button:hover {
    background: var(--dsw-alias-interactive-bg-hover);
    color: var(--dsw-alias-label-primary);
  }

  .popupwindow .row button:active {
    transform: scale(0.985);
  }

  .popupwindow .row button:last-child {
    border-color: var(--dsw-alias-brand-primary);
    background: var(--dsw-alias-brand-primary);
    color: #ffffff;
    font-weight: 600;
  }

  .popupwindow .row button:last-child:hover {
    border-color: var(--dsw-alias-brand-primary-hover);
    background: var(--dsw-alias-brand-primary-hover);
    color: #ffffff;
  }

  .popupwindow .row button:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }
</style>
