/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
)

type Endpoint struct {
	Method     string `json:"method"`
	Path       string `json:"path"`
	Response   any    `json:"response"`
	StatusCode int    `json:"statusCode,omitempty"`
}

type Config struct {
	Endpoints []Endpoint `json:"endpoints"`
	Host      string     `json:"host,omitempty"`
	Port      int        `json:"port,omitempty"`
}

func readConfig(configFile string) Config {
	fileData, err := os.ReadFile(configFile)

	if err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	config := Config{
		Host: "127.0.0.1",
		Port: 8080,
	}
	err = json.Unmarshal(fileData, &config)
	if err != nil {
		log.Fatalf("Error parsing config file: %v", err)
	}

	return config
}

type renderedJSONWriter struct {
	out *string
}

func (w *renderedJSONWriter) Write(p []byte) (n int, err error) {
	*w.out += string(p)
	return len(p), nil
}

var availableMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

func buildRoute(router *gin.Engine, endpoint Endpoint) {
	if !slices.Contains(availableMethods, endpoint.Method) {
		log.Fatalf("Invalid method %s for path %s", endpoint.Method, endpoint.Path)
	}

	router.Handle(endpoint.Method, endpoint.Path, func(c *gin.Context) {
		var body map[string]any
		if err := c.ShouldBindJSON(&body); err != nil {
			body = map[string]any{}
		}

		params := make(map[string]string)
		for _, param := range c.Params {
			params[param.Key] = param.Value
		}

		context := map[string]any{
			"Params": params,
			"Query":  c.Request.URL.Query(),
			"Body":   body,
		}

		respBytes, _ := json.Marshal(endpoint.Response)
		tmpl, err := template.New("resp").Parse(string(respBytes))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var renderedJSON string
		err = tmpl.Execute(&renderedJSONWriter{&renderedJSON}, context)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var resp any
		if err := json.Unmarshal([]byte(renderedJSON), &resp); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.IndentedJSON(endpoint.StatusCode, resp)
	})
}

func buildRoutes(router *gin.Engine, config Config) {
	for _, ep := range config.Endpoints {
		buildRoute(router, ep)
	}
}

var rootCmd = &cobra.Command{
	Use:   "mock-rest",
	Short: "Create a mock REST API",
	Long:  `Create a mock REST API with endpoints defined in a configuration file.`,
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		config := readConfig(args[0])

		router := gin.Default()

		buildRoutes(router, config)

		router.Run(config.Host + ":" + strconv.Itoa(config.Port))
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
