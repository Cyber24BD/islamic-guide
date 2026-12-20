<script lang="ts">
  import { RefreshCw } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn, formatTimeShort, relativeBn } from "../../../lib/i18n/format";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import type { McpCallLogRow } from "../types";

  interface Props {
    logs: McpCallLogRow[];
    onrefresh: () => void;
  }

  let { logs, onrefresh }: Props = $props();
</script>

<section>
  <div class="row-between" style="margin-bottom:10px">
    <h2 class="section-title" style="margin:0">{t("mcp.callLog")}</h2>
    <Button variant="ghost" size="sm" onclick={onrefresh}><RefreshCw size={14} strokeWidth={1.75} />{t("common.refresh")}</Button>
  </div>
  {#if logs.length === 0}
    <div class="card"><EmptyState title={t("mcp.noLogs")} /></div>
  {:else}
    <div class="card log-list">
      {#each logs as row (row.id)}
        <div class="log-row">
          <span class="badge {row.direction === 'server' ? 'badge-primary' : 'badge-accent'}">
            {row.direction === "server" ? t("mcp.directionIn") : t("mcp.directionOut")}
          </span>
          <div class="grow log-main">
            <span class="log-tool" dir="ltr">{row.toolName}</span>
            <span class="hint log-meta" dir="ltr">{row.serverName}</span>
          </div>
          <div class="log-side">
            <span class="badge {row.status === 'ok' ? 'badge-primary' : 'badge-danger'}">{row.status}</span>
            <span class="hint tabular">{toBn(row.durationMs)} ms</span>
            <span class="hint" title={formatTimeShort(row.createdAt)}>{relativeBn(row.createdAt)}</span>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</section>

<style>
  .log-list {
    display: flex;
    flex-direction: column;
    gap: 0;
    padding: 4px 12px;
  }
  .log-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 9px 0;
    border-bottom: 1px solid var(--border);
    flex-wrap: wrap;
  }
  .log-row:last-child {
    border-bottom: 0;
  }
  .log-main {
    display: flex;
    flex-direction: column;
    gap: 1px;
    min-width: 130px;
  }
  .log-tool {
    font-size: var(--type-sm);
    font-weight: 600;
  }
  .log-meta {
    font-size: 11px;
  }
  .log-side {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
</style>
