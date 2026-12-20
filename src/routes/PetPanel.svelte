<script lang="ts">
  import { invoke } from "@tauri-apps/api/core";
  import { emit, listen } from "@tauri-apps/api/event";
  import { resolveResource } from "@tauri-apps/api/path";
  import { getCurrentWindow, getAllWindows, Window } from "@tauri-apps/api/window";
  import { message, open } from "@tauri-apps/plugin-dialog";
  import { onMount } from "svelte";

  let petWindow: Window | null = null;
  let playing = true;

  async function sing() {
    if (playing) {
      await invoke("stop_audio");
      playing = false;
    } else {
      const file = await open({
        multiple: false,
        directory: false,
        filters: [{name: "Audio Files", extensions: ["mp3", "wav", "flac", "ogg"]}]
      });

      if (file) {
        const res = await invoke<string>("play_audio", {file});
        if (res) {
          await message(res, "Error");
          await emit("change_gif", "/chaos/gif/embarrassed.gif");
        } else {
          playing = true;
          emit("change_gif", "/chaos/gif/sing.gif");
          await getCurrentWindow().hide();
        }
      }
    }
  }

  async function onExit() {
    await invoke("stop_audio");
    await petWindow?.close();
    await getCurrentWindow().close();
  }

  async function onInteract() {
    const index = await invoke<number>("get_rand", {min: 1, max: 15});
    switch (index) { 
      case 1:
      case 5:
        await emit("change_gif", "/chaos/gif/drink.gif");
        break;
      case 7:
      case 9:
        await emit("change_gif", "/chaos/gif/money.gif");
        break;
      case 13:
        await emit("change_gif", "/chaos/gif/angry.gif");
        break;
      case 3:
        await emit("change_gif", "/chaos/gif/worry.gif");
        break;
      default:
        await emit("change_gif", "/chaos/gif/magic.gif");
        break;
    }
    const file = await resolveResource(`assets/audio/General Greeting ${index}.ogg`);
    await invoke("play_audio", {file});

    playing = true;

    await getCurrentWindow().hide();
  }

  async function onSendGift() {
    const file = await resolveResource(`assets/audio/gift${await invoke("get_rand", {min: 1, max: 2})}.ogg`);
    await emit("change_gif", "/chaos/gif/drink.gif");
    await invoke("play_audio", {file});

    playing = true;

    await getCurrentWindow().hide();
  }

  onMount(async () => {
    petWindow = (await getAllWindows()).find((w) => w.label === "pet")??null;

    await listen("music_finished", () => {
      playing = false;
    });

    await getCurrentWindow().hide();
  });
</script>

<div class="col">
  {#if !playing}
    <button onclick={onInteract}>互动</button>
    <button onclick={onSendGift}>送礼物</button>
  {/if}
  <button class={playing ? "" : "stop_btn"} onclick={sing}>{playing ? "停止" : "唱歌"}</button>
  <button class="close" onclick={() => {getCurrentWindow().hide()}}>关闭面板</button>
  <button class="exit" onclick={onExit}>退出桌宠</button>
</div>

<style>
  .col {
    display: flex;
    flex-direction: column;
  }
</style>