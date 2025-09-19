<script>
    import Scroller from "@/components/base/Scroller.svelte";
    import SortHeader from "@/components/base/SortHeader.svelte";
    import LogDate from "@/components/logs/LogDate.svelte";
    import LogLevel from "@/components/logs/LogLevel.svelte";
    import ExternalApiClient from "@/utils/ExternalApiClient";
    import CommonHelper from "@/utils/CommonHelper";
    import { createEventDispatcher } from "svelte";
    import { fly } from "svelte/transition";

    const dispatch = createEventDispatcher();

    export let filter = "";
    export let level = "DEBUG";
    export let sort = "-id";

    let logs = [];
    let currentPage = 1;
    let totalPages = 1;
    let total = 0;
    let isLoading = false;
    let bulkSelected = {};

    const perPage = 20;

    $: if (
        typeof sort !== "undefined" ||
        typeof filter !== "undefined" ||
        typeof level !== "undefined"
    ) {
        clearList();
        load(1);
    }

    $: canLoadMore = currentPage < totalPages;

    $: totalBulkSelected = Object.keys(bulkSelected).length;

    $: areAllLogsSelected = logs.length && totalBulkSelected === logs.length;

    export async function load(page = 1) {
        console.log('ExternalLogsList: Starting load, page:', page, 'level:', level);
        isLoading = true;

        try {
            console.log('ExternalLogsList: Calling ExternalApiClient.getActivityLogs');
            const result = await ExternalApiClient.getActivityLogs(page, perPage, level);
            console.log('ExternalLogsList: Received result:', result);

            if (result.success && result.data) {
                console.log('ExternalLogsList: Processing logs, count:', result.data.logs.length);
                const convertedLogs = result.data.logs.map(log => {
                    const converted = ExternalApiClient.convertExternalLog(log);
                    console.log('ExternalLogsList: Converted log:', converted);
                    return converted;
                });

                if (page <= 1) {
                    clearList();
                }

                isLoading = false;
                currentPage = result.data.page;
                totalPages = result.data.totalPages;
                total = result.data.total;

                console.log('ExternalLogsList: Pagination info - page:', currentPage, 'totalPages:', totalPages, 'total:', total);

                // Filter logs based on search term
                const filteredLogs = filter
                    ? convertedLogs.filter(log =>
                        log.message.toLowerCase().includes(filter.toLowerCase()) ||
                        log.data.url?.toLowerCase().includes(filter.toLowerCase()) ||
                        log.data.userAgent?.toLowerCase().includes(filter.toLowerCase())
                    )
                    : convertedLogs;

                console.log('ExternalLogsList: Filtered logs count:', filteredLogs.length);

                logs = page <= 1 ? filteredLogs : [...logs, ...filteredLogs];
                console.log('ExternalLogsList: Final logs array:', logs);

                dispatch("load", logs);
            } else {
                console.error('ExternalLogsList: API returned unsuccessful result:', result);
                throw new Error(result.message || "Failed to fetch logs");
            }
        } catch (err) {
            if (!err?.isAbort) {
                isLoading = false;
                console.error('ExternalLogsList: Error occurred:', err);
                console.error('ExternalLogsList: Error stack:', err.stack);
                clearList();
                // Show error message
                if (typeof window !== 'undefined') {
                    console.error("Failed to load external logs:", err.message);
                }
            }
        }
    }

    function clearList() {
        logs = [];
        bulkSelected = {};
        currentPage = 1;
        totalPages = 1;
        total = 0;
    }

    function toggleSelectAllLogs() {
        if (areAllLogsSelected) {
            deselectAllLogs();
        } else {
            selectAllLogs();
        }
    }

    function deselectAllLogs() {
        bulkSelected = {};
    }

    function selectAllLogs() {
        for (const log of logs) {
            bulkSelected[log.id] = log;
        }
        bulkSelected = bulkSelected;
    }

    function toggleSelectLog(log) {
        if (!bulkSelected[log.id]) {
            bulkSelected[log.id] = log;
        } else {
            delete bulkSelected[log.id];
        }
        bulkSelected = bulkSelected;
    }

    const dateFilenameRegex = /[-:\. ]/gi;

    function downloadSelected() {
        const selected = Object.values(bulkSelected).sort((a, b) => {
            if (a.created < b.created) {
                return 1;
            }
            if (a.created > b.created) {
                return -1;
            }
            return 0;
        });

        if (!selected.length) {
            return;
        }

        if (selected.length == 1) {
            return CommonHelper.downloadJson(
                selected[0],
                "external_log_" + selected[0].created.replaceAll(dateFilenameRegex, "") + ".json",
            );
        }

        const to = selected[0].created.replaceAll(dateFilenameRegex, "");
        const from = selected[selected.length - 1].created.replaceAll(dateFilenameRegex, "");

        return CommonHelper.downloadJson(selected, `${selected.length}_external_logs_${from}_to_${to}.json`);
    }

    function getLogPreviewKeys(log) {
        let keys = [];

        if (!log.data) {
            return keys;
        }

        if (log.data.type === "external_request") {
            const requestKeys = ["status", "execTime", "method", "url", "userIp"];
            for (let key of requestKeys) {
                if (typeof log.data[key] !== "undefined" && log.data[key] !== null) {
                    keys.push({ key });
                }
            }

            if (log.data.referer && !log.data.referer.includes(window.location.host)) {
                keys.push({ key: "referer" });
            }
        }

        if (log.data.errorCode) {
            keys.push({ key: "errorCode", label: "label-danger" });
        }
        if (log.data.errorDetail) {
            keys.push({ key: "errorDetail", label: "label-warning" });
        }

        return keys;
    }
</script>

<Scroller class="table-wrapper">
    <table class="table" class:table-loading={isLoading}>
        <thead>
            <tr>
                <th class="bulk-select-col min-width">
                    {#if isLoading}
                        <span class="loader loader-sm" />
                    {:else}
                        <div class="form-field">
                            <input
                                type="checkbox"
                                id="external_checkbox_0"
                                disabled={!logs.length}
                                checked={areAllLogsSelected}
                                on:change={() => toggleSelectAllLogs()}
                            />
                            <label for="external_checkbox_0" />
                        </div>
                    {/if}
                </th>

                <SortHeader disable class="col-field-level min-width" name="level" bind:sort>
                    <div class="col-header-content">
                        <i class="ri-bookmark-line" />
                        <span class="txt">level</span>
                    </div>
                </SortHeader>

                <SortHeader disable class="col-type-text col-field-message" name="message" bind:sort>
                    <div class="col-header-content">
                        <i class="ri-file-list-2-line" />
                        <span class="txt">message</span>
                    </div>
                </SortHeader>

                <SortHeader disable class="col-type-text col-field-url" name="url" bind:sort>
                    <div class="col-header-content">
                        <i class="ri-links-line" />
                        <span class="txt">URL</span>
                    </div>
                </SortHeader>

                <SortHeader disable class="col-type-date col-field-created" name="created" bind:sort>
                    <div class="col-header-content">
                        <i class={CommonHelper.getFieldTypeIcon("date")} />
                        <span class="txt">created</span>
                    </div>
                </SortHeader>

                <th class="col-type-action min-width" />
            </tr>
        </thead>
        <tbody>
            {#each logs as log (log.id)}
                {@const isExternalRequest = log.data?.type === "external_request"}
                {@const previewKeys = getLogPreviewKeys(log)}
                <tr
                    tabindex="0"
                    class="row-handle"
                    on:click={() => dispatch("select", log)}
                    on:keydown={(e) => {
                        if (e.code === "Enter") {
                            e.preventDefault();
                            dispatch("select", log);
                        }
                    }}
                >
                    <td class="bulk-select-col min-width">
                        <div class="form-field" on:click|stopPropagation>
                            <input
                                type="checkbox"
                                id="external_checkbox_{log.id}"
                                checked={bulkSelected[log.id]}
                                on:change={() => toggleSelectLog(log)}
                            />
                            <label for="external_checkbox_{log.id}" />
                        </div>
                    </td>

                    <td class="col-type-text col-field-level min-width">
                        <LogLevel level={log.level} />
                    </td>

                    <td class="col-type-text col-field-message">
                        <div class="flex flex-gap-10">
                            <span class="txt-ellipsis">{log.message}</span>
                        </div>
                        {#if previewKeys.length}
                            <div class="flex flex-wrap flex-gap-10 m-t-10">
                                {#each previewKeys as keyItem}
                                    <span class="label label-sm {keyItem.label || ''}">
                                        {#if isExternalRequest && keyItem.key === "execTime"}
                                            {keyItem.key}: {log.data[keyItem.key]}ms
                                        {:else if isExternalRequest && keyItem.key === "status"}
                                            {keyItem.key}: {log.data[keyItem.key]}
                                        {:else}
                                            {keyItem.key}: {CommonHelper.stringifyValue(
                                                log.data[keyItem.key],
                                                "N/A",
                                                80,
                                            )}
                                        {/if}
                                    </span>
                                {/each}
                            </div>
                        {/if}
                    </td>

                    <td class="col-type-text col-field-url">
                        <span class="txt-ellipsis" title={log.data?.url}>
                            {log.data?.url || "N/A"}
                        </span>
                    </td>

                    <td class="col-type-date col-field-created">
                        <LogDate date={log.created} />
                    </td>

                    <td class="col-type-action min-width">
                        <i class="ri-arrow-right-line" />
                    </td>
                </tr>
            {:else}
                {#if isLoading}
                    <tr>
                        <td colspan="99" class="p-xs">
                            <span class="skeleton-loader m-0" />
                        </td>
                    </tr>
                {:else}
                    <tr>
                        <td colspan="99" class="txt-center txt-hint p-xs">
                            <h6>No external logs found.</h6>
                            {#if filter?.length}
                                <button
                                    type="button"
                                    class="btn btn-hint btn-expanded m-t-sm"
                                    on:click={() => (filter = "")}
                                >
                                    <span class="txt">Clear filters</span>
                                </button>
                            {/if}
                        </td>
                    </tr>
                {/if}
            {/each}
        </tbody>
    </table>
</Scroller>

{#if logs.length && canLoadMore}
    <div class="block txt-center m-t-sm">
        <button
            type="button"
            class="btn btn-lg btn-secondary btn-expanded"
            class:btn-loading={isLoading}
            class:btn-disabled={isLoading}
            on:click={() => load(currentPage + 1)}
        >
            <span class="txt">Load more</span>
        </button>
    </div>
{/if}

{#if totalBulkSelected}
    <div class="bulkbar" transition:fly={{ duration: 150, y: 5 }}>
        <div class="txt">
            Selected <strong>{totalBulkSelected}</strong>
            {totalBulkSelected === 1 ? "log" : "logs"}
        </div>
        <button
            type="button"
            class="btn btn-xs btn-transparent btn-outline p-l-5 p-r-5"
            on:click={() => deselectAllLogs()}
        >
            <span class="txt">Reset</span>
        </button>
        <div class="flex-fill" />
        <button type="button" class="btn btn-sm" on:click={downloadSelected}>
            <span class="txt">Download as JSON</span>
        </button>
    </div>
{/if}

<style>
    .bulkbar {
        position: sticky;
        margin-top: var(--smSpacing);
        bottom: var(--baseSpacing);
    }
    .col-field-level {
        min-width: 100px;
    }
    .col-field-message {
        min-width: 400px;
    }
    .col-field-url {
        min-width: 300px;
    }
</style>