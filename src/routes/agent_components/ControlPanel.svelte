<script lang="ts">
  const { setPage } = $props();
  let sessions: string[] = $state([]);

  async function newSession() {
    if (sessions.length === 0 || sessions[sessions.length - 1] !== "新会话") {
      sessions.push("新会话");
    }
    setPage(0, "新会话");
  }
</script>

<div class="col">
  <div class="controls">
    <button onclick={newSession}>新建会话</button>
    <button onclick={() => setPage(1)}>设置</button>
  </div>
  <div class="sessions">
    <span onmousedown={(e) => {e.preventDefault()}}>会话</span>
    <ul>
      {#each sessions as session}
        <li>
          <button onclick={() => {setPage(0, session)}}>{session}</button>
        </li>
      {:else}
        <div class="col">
          <span class="head" onmousedown={(e) => {e.preventDefault()}}>还没有会话</span>
          <span onmousedown={(e) => {e.preventDefault()}}>开启一个新会话即可在此查看</span>
        </div>
      {/each}
    </ul>
  </div>
</div>

<style>
  .col {
    display: flex;
    flex-direction: column;
  }
  .controls {
    display: flex;
    flex-direction: column;
  }
  .sessions {
    display: flex;
    flex-direction: column;
  }
</style>