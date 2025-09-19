/**
 * External API client for fetching logs from external WCMS API
 */
class ExternalApiClient {
    constructor(baseUrl = "") {
        // Use the PocketBase proxy endpoint instead of direct external API
        this.baseUrl = baseUrl;
    }

    /**
     * Fetch activity logs from external API
     * @param {number} page - Page number (1-based)
     * @param {number} pageSize - Number of logs per page
     * @param {string} level - Log level filter (DEBUG, INFO, WARN, ERROR)
     * @param {Object} options - Additional options
     * @returns {Promise<Object>} API response
     */
    async getActivityLogs(page = 1, pageSize = 20, level = "", options = {}) {
        const params = new URLSearchParams({
            page: page.toString(),
            pageSize: pageSize.toString(),
            ...options
        });

        // Only add level parameter if it's provided
        if (level) {
            params.append('level', level);
        }

        const url = `${this.baseUrl}/api/external-logs?${params}`;

        console.log('Fetching external logs from PocketBase proxy:', url);

        try {
            const response = await fetch(url, {
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json',
                    'Accept': 'application/json',
                },
            });

            console.log('Response status:', response.status);
            console.log('Response headers:', response.headers);

            if (!response.ok) {
                const errorText = await response.text();
                console.error('Response error text:', errorText);
                throw new Error(`HTTP error! status: ${response.status}, message: ${errorText}`);
            }

            const data = await response.json();
            console.log('External API response:', data);
            return data;
        } catch (error) {
            console.error('Failed to fetch external logs:', error);
            console.error('Error details:', {
                name: error.name,
                message: error.message,
                stack: error.stack
            });
            throw error;
        }
    }

    /**
     * Convert external log format to internal format for compatibility
     * @param {Object} externalLog - External log object
     * @returns {Object} Converted log object
     */
    convertExternalLog(externalLog) {
        return {
            id: externalLog.id,
            logId: externalLog.logId,
            level: this.mapLogLevel(externalLog.level),
            message: externalLog.message,
            created: externalLog.createdAt,
            data: {
                type: "external_request",
                userId: externalLog.userId,
                execTime: externalLog.execTimeMs,
                status: externalLog.dataStatus,
                method: externalLog.dataMethod,
                url: externalLog.dataUrl,
                referer: externalLog.dataReferer,
                auth: externalLog.dataAuth,
                remoteIp: externalLog.remoteIp,
                userIp: externalLog.userIp,
                userAgent: externalLog.userAgent,
                errorCode: externalLog.errorCode,
                errorDetail: externalLog.errorDetail,
                meta: externalLog.meta,
                urlPath: externalLog.urlPath,
                urlQuery: externalLog.urlQuery,
                dataType: externalLog.dataType
            }
        };
    }

    /**
     * Map external log levels to internal log levels
     * @param {string} externalLevel - External log level
     * @returns {number} Internal log level
     */
    mapLogLevel(externalLevel) {
        const levelMap = {
            'DEBUG': -4,
            'INFO': 0,
            'WARN': 4,
            'ERROR': 8
        };
        return levelMap[externalLevel] || 0;
    }
}

export default new ExternalApiClient();