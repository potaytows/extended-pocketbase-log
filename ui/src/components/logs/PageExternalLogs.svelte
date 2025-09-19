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

    $pageTitle = "External API Log";

    const LOG_QUERY_KEY = "logId";

    const initialQueryParams = new URLSearchParams($querystring);

    let logViewPanel;
    let refreshKey = 1;
    let filter = initialQueryParams.get("filter") || "";
    // Explicitly default to empty string for "All Levels" if no query param
    // Handle "null" string from URL params
    let levelParam = initialQueryParams.get("level");
    let level = (levelParam === "null" || levelParam === null) ? "" : levelParam;

    // Log initial values for debugging
    console.log("PageExternalLogs initial level:", level, "levelParam:", levelParam, "filter:", filter);

    const levelOptions = [
        { value: "", label: "All Levels" },  // Add option for all levels
        { value: "DEBUG", label: "DEBUG" },
        { value: "INFO", label: "INFO" },
        { value: "WARN", label: "WARN" },
        { value: "ERROR", label: "ERROR" }
    ];

    $: if (initialQueryParams.get(LOG_QUERY_KEY) && logViewPanel) {
        logViewPanel.show(initialQueryParams.get(LOG_QUERY_KEY));
    }

    // Only update query params when values actually change after initialization
    let initialized = false;
    $: if (initialized && (typeof filter !== "undefined" || typeof level !== "undefined")) {
        updateQueryParams();
    }
    // Mark as initialized after first tick
    $: if (!initialized) {
        setTimeout(() => { initialized = true; }, 0);
    }

    function refresh() {
        refreshKey++;
    }

    function updateQueryParams(extra = {}) {
        let queryParams = {};
        queryParams.filter = filter || null;
        // Don't set level to null when it's empty string (All Levels)
        queryParams.level = level === "" ? null : level;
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
                            <option value={option.value} selected={option.value === level}>{option.label}</option>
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


    </div>

    {#key refreshKey}
        <ExternalLogsList
            bind:filter
            bind:level
            on:select={(e) => logViewPanel?.show(e?.detail)}
            on:load={() => console.log("ExternalLogsList loaded with level:", level)}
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