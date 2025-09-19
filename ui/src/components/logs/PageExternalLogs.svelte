<script>
    import { querystring } from "svelte-spa-router";
    import { pageTitle } from "@/stores/app";
    import CommonHelper from "@/utils/CommonHelper";
    import tooltip from "@/actions/tooltip";
    import Field from "@/components/base/Field.svelte";
    import PageWrapper from "@/components/base/PageWrapper.svelte";
    import Searchbar from "@/components/base/Searchbar.svelte";
    import RefreshButton from "@/components/base/RefreshButton.svelte";
    import ExternalLogsList from "@/components/logs/ExternalLogsList.svelte";
    import LogViewPanel from "@/components/logs/LogViewPanel.svelte";

    $pageTitle = "External API Logs";

    const LOG_QUERY_KEY = "logId";

    const initialQueryParams = new URLSearchParams($querystring);

    let logViewPanel;
    let refreshKey = 1;
    let filter = initialQueryParams.get("filter") || "";
    let level = initialQueryParams.get("level") || "DEBUG";

    const levelOptions = [
        { value: "DEBUG", label: "DEBUG" },
        { value: "INFO", label: "INFO" },
        { value: "WARN", label: "WARN" },
        { value: "ERROR", label: "ERROR" }
    ];

    $: if (initialQueryParams.get(LOG_QUERY_KEY) && logViewPanel) {
        logViewPanel.show(initialQueryParams.get(LOG_QUERY_KEY));
    }

    $: if (typeof filter !== "undefined" || typeof level !== "undefined") {
        updateQueryParams();
    }

    function refresh() {
        refreshKey++;
    }

    function updateQueryParams(extra = {}) {
        let queryParams = {};
        queryParams.filter = filter || null;
        queryParams.level = level || null;
        CommonHelper.replaceHashQueryParams(Object.assign(queryParams, extra));
    }
</script>

<PageWrapper>
    <div class="page-header-wrapper m-b-0">
        <header class="page-header">
            <nav class="breadcrumbs">
                <div class="breadcrumb-item">{$pageTitle}</div>
            </nav>

            <RefreshButton on:refresh={() => refresh()} />

            <div class="flex-fill" />

            <div class="inline-flex flex-gap-10">
                <Field class="form-field form-field-select m-0" let:uniqueId>
                    <label for={uniqueId}>Level:</label>
                    <select id={uniqueId} bind:value={level}>
                        {#each levelOptions as option}
                            <option value={option.value}>{option.label}</option>
                        {/each}
                    </select>
                </Field>
            </div>
        </header>

        <Searchbar
            value={filter}
            placeholder="Search in messages, URLs, or user agents"
            on:submit={(e) => (filter = e.detail)}
        />

        <div class="block txt-sm txt-hint m-t-xs m-b-base">
            <p>
                <strong>External API Logs</strong> - Activity logs from the WCMS API.
                <br>
                <strong>Level:</strong> DEBUG (0), INFO (0), WARN (4), ERROR (8)
            </p>
        </div>
    </div>

    {#key refreshKey}
        <ExternalLogsList
            bind:filter
            bind:level
            on:select={(e) => logViewPanel?.show(e?.detail)}
        />
    {/key}
</PageWrapper>

<LogViewPanel
    bind:this={logViewPanel}
    on:show={(e) => {
        let query = {};
        query[LOG_QUERY_KEY] = e.detail?.id || null;
        CommonHelper.replaceHashQueryParams(query);
    }}
    on:hide={() => {
        let query = {};
        query[LOG_QUERY_KEY] = null;
        CommonHelper.replaceHashQueryParams(query);
    }}
/>