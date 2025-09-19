<script>
    import Scroller from "@/components/base/Scroller.svelte";
    import SortHeader from "@/components/base/SortHeader.svelte";
    import LogDate from "@/components/logs/LogDate.svelte";
    import LogLevel from "@/components/logs/LogLevel.svelte";
    import ExternalApiClient from "@/utils/ExternalApiClient";
    import CommonHelper from "@/utils/CommonHelper";
    import { createEventDispatcher, onMount } from "svelte";
    import { fly } from "svelte/transition";

    const dispatch = createEventDispatcher();

    export let filter = "";
    export let level = "";  // Empty string means show all levels (default)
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

    // Load all levels on mount if no specific level is set
    onMount(() => {
        console.log("ExternalLogsList mounted with level:", level);
        // Initial load is handled by the reactive statement below
    });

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

        // Add user information if available
        if (log.data.meta?.userEmail) {
            keys.push({
                key: "user",
                value: log.data.meta.userEmail,
                icon: "ri-user-line",
                label: "label-info"
            });
        }

        // Add action/method with better formatting
        if (log.data.method) {
            const actionLabels = {
                "CREATE": { label: "label-success", icon: "ri-add-circle-line" },
                "READ": { label: "label-info", icon: "ri-eye-line" },
                "UPDATE": { label: "label-warning", icon: "ri-edit-line" },
                "DELETE": { label: "label-danger", icon: "ri-delete-bin-line" },
                "LIST": { label: "label-secondary", icon: "ri-list-check" }
            };
            const actionInfo = actionLabels[log.data.method] || { label: "", icon: "ri-information-line" };
            keys.push({
                key: "action",
                value: log.data.method,
                icon: actionInfo.icon,
                label: actionInfo.label
            });
        }

        // Add collection info
        if (log.data.meta?.collection) {
            keys.push({
                key: "collection",
                value: log.data.meta.collection,
                icon: "ri-folder-line"
            });
        }

        // Add status with color coding
        if (log.data.status) {
            const statusLabel = log.data.status >= 400 ? "label-danger" :
                               log.data.status >= 300 ? "label-warning" : "label-success";
            keys.push({
                key: "status",
                value: log.data.status,
                label: statusLabel
            });
        }

        // Add execution time if available
        if (log.data.execTime) {
            keys.push({
                key: "time",
                value: log.data.execTime + "ms",
                icon: "ri-timer-line"
            });
        }

        // Add IP address if available
        if (log.data.userIp) {
            keys.push({
                key: "IP",
                value: log.data.userIp,
                icon: "ri-global-line"
            });
        }

        // Add error information
        if (log.data.errorCode) {
            keys.push({ key: "errorCode", value: log.data.errorCode, label: "label-danger" });
        }
        if (log.data.errorDetail) {
            keys.push({ key: "error", value: log.data.errorDetail, label: "label-danger" });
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

                <SortHeader disable class="col-type-text col-field-user" name="user" bind:sort>
                    <div class="col-header-content">
                        <i class="ri-user-line" />
                        <span class="txt">User</span>
                    </div>
                </SortHeader>

                <SortHeader disable class="col-type-text col-field-action" name="action" bind:sort>
                    <div class="col-header-content">
                        <i class="ri-tools-line" />
                        <span class="txt">Action</span>
                    </div>
                </SortHeader>

                <SortHeader disable class="col-type-text col-field-details" name="details" bind:sort>
                    <div class="col-header-content">
                        <i class="ri-information-line" />
                        <span class="txt">Details</span>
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
                {@const actionInfo = {
                    "CREATE": { color: "txt-success", icon: "ri-add-circle-fill", text: "Created" },
                    "READ": { color: "txt-info", icon: "ri-eye-fill", text: "Viewed" },
                    "UPDATE": { color: "txt-warning", icon: "ri-edit-fill", text: "Updated" },
                    "DELETE": { color: "txt-danger", icon: "ri-delete-bin-fill", text: "Deleted" },
                    "LIST": { color: "txt-hint", icon: "ri-list-check", text: "Listed" }
                }[log.data?.method] || { color: "txt-hint", icon: "ri-information-fill", text: log.data?.method || "Unknown" }}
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

                    <td class="col-type-text col-field-user">
                        {#if log.data?.meta?.userEmail}
                            <div class="flex align-items-center flex-gap-5">
                                <i class="ri-user-fill txt-hint" />
                                <span class="txt-ellipsis">{log.data.meta.userEmail}</span>
                            </div>
                            {#if log.data.meta.username}
                                <div class="txt-hint txt-sm">@{log.data.meta.username}</div>
                            {/if}
                        {:else}
                            <span class="txt-hint">Guest/System</span>
                        {/if}
                    </td>

                    <td class="col-type-text col-field-action">
                        <div class="flex align-items-center flex-gap-5 {actionInfo.color}">
                            <i class="{actionInfo.icon}" />
                            <span class="txt-bold">{actionInfo.text}</span>
                        </div>

                        {#if log.data?.meta?.collection}
                            <div class="txt-sm txt-hint m-t-5">
                                <i class="ri-folder-2-line" />
                                {log.data.meta.collection}
                            </div>
                        {/if}
                    </td>

                    <td class="col-type-text col-field-details">
                        <div class="flex flex-column flex-gap-5">
                            <!-- Main message -->
                            <div class="txt-ellipsis" title={log.message}>
                                {log.message}
                            </div>

                            <!-- Status badges -->
                            <div class="flex flex-wrap flex-gap-5">
                                {#if log.data?.status}
                                    {@const statusClass = log.data.status >= 400 ? "label-danger" :
                                                         log.data.status >= 300 ? "label-warning" : "label-success"}
                                    <span class="label label-sm {statusClass}">
                                        <i class="ri-signal-wifi-line" />
                                        {log.data.status}
                                    </span>
                                {/if}

                                {#if log.data?.execTime}
                                    <span class="label label-sm">
                                        <i class="ri-timer-line" />
                                        {log.data.execTime}ms
                                    </span>
                                {/if}

                                {#if log.data?.userIp}
                                    <span class="label label-sm">
                                        <i class="ri-global-line" />
                                        {log.data.userIp}
                                    </span>
                                {/if}

                                {#if log.data?.errorDetail}
                                    <span class="label label-sm label-danger" title={log.data.errorDetail}>
                                        <i class="ri-error-warning-line" />
                                        Error
                                    </span>
                                {/if}
                            </div>

                            <!-- URL if available -->
                            {#if log.data?.url}
                                <div class="txt-sm txt-hint txt-ellipsis" title={log.data.url}>
                                    <i class="ri-link" />
                                    {log.data.url}
                                </div>
                            {/if}
                        </div>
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
    .col-field-user {
        min-width: 200px;
    }
    .col-field-action {
        min-width: 150px;
    }
    .col-field-details {
        min-width: 400px;
    }
    .txt-success {
        color: var(--successColor);
    }
    .txt-info {
        color: var(--infoColor);
    }
    .txt-warning {
        color: var(--warningColor);
    }
    .txt-danger {
        color: var(--dangerColor);
    }
</style>