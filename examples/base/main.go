package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/ghupdate"
	"github.com/pocketbase/pocketbase/plugins/jsvm"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"
	"github.com/pocketbase/pocketbase/tools/hook"
	"github.com/pocketbase/pocketbase/tools/osutils"
)

func main() {
	app := pocketbase.New()

	// ---------------------------------------------------------------
	// Optional plugin flags:
	// ---------------------------------------------------------------

	var hooksDir string
	app.RootCmd.PersistentFlags().StringVar(
		&hooksDir,
		"hooksDir",
		"",
		"the directory with the JS app hooks",
	)

	var hooksWatch bool
	app.RootCmd.PersistentFlags().BoolVar(
		&hooksWatch,
		"hooksWatch",
		true,
		"auto restart the app on pb_hooks file change; it has no effect on Windows",
	)

	var hooksPool int
	app.RootCmd.PersistentFlags().IntVar(
		&hooksPool,
		"hooksPool",
		15,
		"the total prewarm goja.Runtime instances for the JS app hooks execution",
	)

	var migrationsDir string
	app.RootCmd.PersistentFlags().StringVar(
		&migrationsDir,
		"migrationsDir",
		"",
		"the directory with the user defined migrations",
	)

	var automigrate bool
	app.RootCmd.PersistentFlags().BoolVar(
		&automigrate,
		"automigrate",
		true,
		"enable/disable auto migrations",
	)

	var publicDir string
	app.RootCmd.PersistentFlags().StringVar(
		&publicDir,
		"publicDir",
		defaultPublicDir(),
		"the directory to serve static files",
	)

	var indexFallback bool
	app.RootCmd.PersistentFlags().BoolVar(
		&indexFallback,
		"indexFallback",
		true,
		"fallback the request to index.html on missing static path, e.g. when pretty urls are used with SPA",
	)

	app.RootCmd.ParseFlags(os.Args[1:])

	// ---------------------------------------------------------------
	// Plugins and hooks:
	// ---------------------------------------------------------------

	// load jsvm (pb_hooks and pb_migrations)
	jsvm.MustRegister(app, jsvm.Config{
		MigrationsDir: migrationsDir,
		HooksDir:      hooksDir,
		HooksWatch:    hooksWatch,
		HooksPoolSize: hooksPool,
	})

	// migrate command (with js templates)
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		TemplateLang: migratecmd.TemplateLangJS,
		Automigrate:  automigrate,
		Dir:          migrationsDir,
	})

	// GitHub selfupdate
	ghupdate.MustRegister(app, app.RootCmd, ghupdate.Config{})

	// Helper function to send activity log to external API
	sendActivityLog := func(action string, recordId string, collection string, requestInfo *core.RequestInfo, status int, errorMsg string) {
		// Determine who performed the action
		actor := "Guest"
		if requestInfo != nil && requestInfo.Auth != nil {
			actor = requestInfo.Auth.GetString("email")
			if actor == "" {
				actor = requestInfo.Auth.GetString("username")
				if actor == "" {
					actor = "User " + requestInfo.Auth.Id
				}
			}
		}

		// Prepare log data
		logData := map[string]interface{}{
			"logId":      fmt.Sprintf("%s_%s_%d", action, recordId, time.Now().Unix()),
			"level":      "INFO",
			"message":    fmt.Sprintf("%s %s on collection %s", actor, action, collection),
			"dataMethod": action,
			"dataUrl":    fmt.Sprintf("/api/collections/%s/records/%s", collection, recordId),
			"dataStatus": status,
			"dataType":   "CRUD_OPERATION",
			"execTimeMs": 0,
		}

		// Add user information if available
		if requestInfo != nil {
			if requestInfo.Auth != nil {
				logData["userId"] = requestInfo.Auth.Id
				logData["dataAuth"] = requestInfo.Auth.GetString("email")

				// Add detailed user info to meta field
				meta := map[string]interface{}{
					"userId":       requestInfo.Auth.Id,
					"userEmail":    requestInfo.Auth.GetString("email"),
					"username":     requestInfo.Auth.GetString("username"),
					"userCollection": requestInfo.Auth.Collection().Name,
					"recordId":     recordId,
					"collection":   collection,
					"action":       action,
				}

				// Add role if available
				if role := requestInfo.Auth.GetString("role"); role != "" {
					meta["userRole"] = role
				}

				logData["meta"] = meta
			}

			// Add request details
			logData["userIp"] = requestInfo.Headers["X-Forwarded-For"]
			if logData["userIp"] == nil || logData["userIp"] == "" {
				logData["userIp"] = requestInfo.Headers["X-Real-IP"]
			}
			logData["userAgent"] = requestInfo.Headers["User-Agent"]
		}

		// Add error details if any
		if errorMsg != "" {
			logData["level"] = "ERROR"
			logData["errorDetail"] = errorMsg
		}

		// Send to external API
		go func() {
			jsonData, err := json.Marshal(logData)
			if err != nil {
				log.Printf("Failed to marshal activity log: %v\n", err)
				return
			}

			resp, err := http.Post(
				"http://10.4.32.149:3020/api/v1/wcms/activity-logs",
				"application/json",
				bytes.NewBuffer(jsonData),
			)
			if err != nil {
				log.Printf("Failed to send activity log: %v\n", err)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusCreated {
				body, _ := io.ReadAll(resp.Body)
				log.Printf("Activity log API returned status %d: %s\n", resp.StatusCode, body)
			} else {
				fmt.Printf("✓ Activity logged: %s on %s by user %v\n", action, collection, logData["userId"])
			}
		}()
	}

	// Hook for CREATE operations
	app.OnRecordCreateRequest().Bind(&hook.Handler[*core.RecordRequestEvent]{
		Func: func(e *core.RecordRequestEvent) error {
			requestInfo, _ := e.RequestInfo()

			// Execute the actual create operation
			err := e.Next()

			// Determine status and error
			status := 201
			errorMsg := ""
			if err != nil {
				status = 400
				errorMsg = err.Error()
			}

			// Send activity log
			sendActivityLog("CREATE", e.Record.Id, e.Collection.Name, requestInfo, status, errorMsg)

			return err
		},
	})

	// Hook for READ operations
	// app.OnRecordViewRequest().Bind(&hook.Handler[*core.RecordRequestEvent]{
	// 	Func: func(e *core.RecordRequestEvent) error {
	// 		requestInfo, _ := e.RequestInfo()

	// 		err := e.Next()

	// 		status := 200
	// 		errorMsg := ""
	// 		if err != nil {
	// 			status = 404
	// 			errorMsg = err.Error()
	// 		}

	// 		sendActivityLog("READ", e.Record.Id, e.Collection.Name, requestInfo, status, errorMsg)

	// 		return err
	// 	},
	// })

	// Hook for UPDATE operations
	app.OnRecordUpdateRequest().Bind(&hook.Handler[*core.RecordRequestEvent]{
		Func: func(e *core.RecordRequestEvent) error {
			requestInfo, _ := e.RequestInfo()

			err := e.Next()

			status := 200
			errorMsg := ""
			if err != nil {
				status = 400
				errorMsg = err.Error()
			}

			sendActivityLog("UPDATE", e.Record.Id, e.Collection.Name, requestInfo, status, errorMsg)

			return err
		},
	})

	// Hook for DELETE operations
	app.OnRecordDeleteRequest().Bind(&hook.Handler[*core.RecordRequestEvent]{
		Func: func(e *core.RecordRequestEvent) error {
			requestInfo, _ := e.RequestInfo()
			recordId := e.Record.Id
			collectionName := e.Collection.Name

			err := e.Next()

			status := 204
			errorMsg := ""
			if err != nil {
				status = 400
				errorMsg = err.Error()
			}

			sendActivityLog("DELETE", recordId, collectionName, requestInfo, status, errorMsg)

			return err
		},
	})

	// // Hook for LIST operations
	// app.OnRecordsListRequest().Bind(&hook.Handler[*core.RecordsListRequestEvent]{
	// 	Func: func(e *core.RecordsListRequestEvent) error {
	// 		requestInfo, _ := e.RequestInfo()

	// 		err := e.Next()

	// 		status := 200
	// 		errorMsg := ""
	// 		if err != nil {
	// 			status = 400
	// 			errorMsg = err.Error()
	// 		}

	// 		// For list operations, use collection name as identifier
	// 		sendActivityLog("LIST", "multiple", e.Collection.Name, requestInfo, status, errorMsg)

	// 		return err
	// 	},
	// })

	// Hook for COLLECTION CREATE operations
	app.OnCollectionCreateRequest().Bind(&hook.Handler[*core.CollectionRequestEvent]{
		Func: func(e *core.CollectionRequestEvent) error {
			requestInfo, _ := e.RequestInfo()

			// Execute the actual create operation
			err := e.Next()

			// Determine status and error
			status := 201
			errorMsg := ""
			if err != nil {
				status = 400
				errorMsg = err.Error()
			}

			// Send activity log for collection creation
			sendActivityLog("CREATE_COLLECTION", e.Collection.Id, e.Collection.Name, requestInfo, status, errorMsg)

			return err
		},
	})

	// Hook for COLLECTION UPDATE operations
	app.OnCollectionUpdateRequest().Bind(&hook.Handler[*core.CollectionRequestEvent]{
		Func: func(e *core.CollectionRequestEvent) error {
			requestInfo, _ := e.RequestInfo()

			// Execute the actual update operation
			err := e.Next()

			// Determine status and error
			status := 200
			errorMsg := ""
			if err != nil {
				status = 400
				errorMsg = err.Error()
			}

			// Send activity log for collection update
			sendActivityLog("UPDATE_COLLECTION", e.Collection.Id, e.Collection.Name, requestInfo, status, errorMsg)

			return err
		},
	})

	// Hook for COLLECTION DELETE operations
	app.OnCollectionDeleteRequest().Bind(&hook.Handler[*core.CollectionRequestEvent]{
		Func: func(e *core.CollectionRequestEvent) error {
			requestInfo, _ := e.RequestInfo()
			collectionId := e.Collection.Id
			collectionName := e.Collection.Name

			// Execute the actual delete operation
			err := e.Next()

			// Determine status and error
			status := 204
			errorMsg := ""
			if err != nil {
				status = 400
				errorMsg = err.Error()
			}

			// Send activity log for collection deletion
			sendActivityLog("DELETE_COLLECTION", collectionId, collectionName, requestInfo, status, errorMsg)

			return err
		},
	})

	// External logs proxy endpoint
	app.OnServe().Bind(&hook.Handler[*core.ServeEvent]{
		Func: func(e *core.ServeEvent) error {
			// Add the external logs proxy route
			e.Router.GET("/api/external-logs", func(e *core.RequestEvent) error {
				// Get query parameters
				page := e.Request.URL.Query().Get("page")
				pageSize := e.Request.URL.Query().Get("pageSize")
				level := e.Request.URL.Query().Get("level")

				if page == "" {
					page = "1"
				}
				if pageSize == "" {
					pageSize = "20"
				}

				// Build external API URL
				var externalURL string
				if level == "" {
					// Don't include level parameter when empty (means "All Levels")
					externalURL = fmt.Sprintf("http://10.4.32.149:3020/api/v1/wcms/activity-logs?page=%s&pageSize=%s",
						page, pageSize)
				} else {
					externalURL = fmt.Sprintf("http://10.4.32.149:3020/api/v1/wcms/activity-logs?page=%s&pageSize=%s&level=%s",
						page, pageSize, level)
				}

				// Make request to external API
				resp, err := http.Get(externalURL)
				if err != nil {
					return e.InternalServerError("Failed to fetch external logs", err)
				}
				defer resp.Body.Close()

				// Read response body
				body, err := io.ReadAll(resp.Body)
				if err != nil {
					return e.InternalServerError("Failed to read external API response", err)
				}

				// Set response headers
				e.Response.Header().Set("Content-Type", "application/json")

				// Return the response from external API
				_, err = e.Response.Write(body)
				return err
			})

			return e.Next()
		},
		Priority: 100, // execute before static handler
	})

	// static route to serves files from the provided public dir
	// (if publicDir exists and the route path is not already defined)
	app.OnServe().Bind(&hook.Handler[*core.ServeEvent]{
		Func: func(e *core.ServeEvent) error {
			if !e.Router.HasRoute(http.MethodGet, "/{path...}") {
				e.Router.GET("/{path...}", apis.Static(os.DirFS(publicDir), indexFallback))
			}

			return e.Next()
		},
		Priority: 999, // execute as latest as possible to allow users to provide their own route
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

// the default pb_public dir location is relative to the executable
func defaultPublicDir() string {
	if osutils.IsProbablyGoRun() {
		return "./pb_public"
	}

	return filepath.Join(os.Args[0], "../pb_public")
}
