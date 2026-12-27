<script lang="ts">
  import { invoke } from "@tauri-apps/api/core";
  import { listen } from "@tauri-apps/api/event";
  import { resolveResource } from "@tauri-apps/api/path";
  import {
    getAllWindows,
    getCurrentWindow,
    PhysicalPosition,
    Window,
  } from "@tauri-apps/api/window";
  import {
    restoreStateCurrent,
    saveWindowState,
    StateFlags,
  } from "@tauri-apps/plugin-window-state";
  import { onDestroy, onMount } from "svelte";

  let gif = $state("/gif/wave.gif");

  let window = getCurrentWindow();
  let petPanelWindow: Window | null = null;

  async function onPetContextMenu(e: MouseEvent) {
    e.preventDefault();

    if (!(await petPanelWindow?.isVisible())) {
      const petPos = await window.innerPosition();
      const panelSize = await petPanelWindow?.innerSize();
      await petPanelWindow?.setPosition(
        new PhysicalPosition(
          petPos.x - (panelSize?.width ?? 0),
          petPos.y - (panelSize?.height ?? 0),
        ),
      );
      await petPanelWindow?.show();
    } else {
      await petPanelWindow?.hide();
    }
  }

  function onPetMouseDown(e: MouseEvent) {
    e.preventDefault();

    if (e.button === 0) {
      window.startDragging();
    }
  }

  onMount(async () => {
    petPanelWindow =
      (await getAllWindows()).find((w) => w.label === "pet_panel") ?? null;

    const file = await resolveResource(
      `assets/audio/greet${await invoke("get_rand", { min: 1, max: 2 })}.ogg`,
    );
    await invoke("play_audio", { file });

    await restoreStateCurrent(StateFlags.ALL);

    await listen<string>("change_gif", (e) => {
      if (gif !== "/gif/sing.gif") {
        gif = e.payload;
      }
    });

    await listen("music_finished", async () => {
      gif = `/gif/${await invoke("get_rand", { min: 1, max: 7 })}.gif`;
    });
  });

  onDestroy(async () => {
    await saveWindowState(StateFlags.ALL);
  });
</script>

<div>
  <img
    class="pet_gif"
    src={gif}
    alt=""
    draggable="false"
    onmousedown={onPetMouseDown}
    oncontextmenu={onPetContextMenu}
  />
</div>

<style>
  div {
    background-color: transparent;
  }

  .pet_gif {
    position: fixed;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
    user-select: none;
    -webkit-user-select: none;
    -webkit-user-drag: none;
    -moz-user-select: none;
    pointer-events: auto;
  }
</style>
