package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	tea "github.com/charmbracelet/bubbletea"
)

func (m model) handleCreateProject(msg createProjectMsg) (tea.Model, tea.Cmd) {
	// Start project creation
	cmd := func() tea.Msg {
		err := createProject(msg.name, getGoModulePath(msg.name))
		if err != nil {
			return creationCompleteMsg{success: false, msg: err.Error()}
		}
		return creationCompleteMsg{success: true, msg: fmt.Sprintf("Project '%s' created successfully!", msg.name)}
	}

	return m, cmd
}


func (m model) handleCreationComplete(msg creationCompleteMsg) (tea.Model, tea.Cmd) {
	// Show completion message and return to menu
	m.state = menuState
	return m, tea.Quit
}

func createProject(projectName, goModulePath string) error {
	// Get template directory
	templateDir := getTemplateDirectory()
	if templateDir == "" {
		return fmt.Errorf("could not find go-hex template")
	}

	// Get project location
	projectLocation := getProjectLocation(projectName)

	return createProjectAtPath(projectName, projectLocation)
}

func createProjectAtPath(projectName, projectPath string) error {
	// Get template directory
	templateDir := getTemplateDirectory()
	if templateDir == "" {
		return fmt.Errorf("could not find go-hex template")
	}

	// Create full project location
	fullProjectPath := filepath.Join(projectPath, projectName)

	// Create project directory
	if err := os.MkdirAll(fullProjectPath, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	// Get module path
	goModulePath := getGoModulePath(projectName)

	// Copy template files
	if err := copyDirectory(templateDir, fullProjectPath, projectName, goModulePath); err != nil {
		return fmt.Errorf("failed to copy template files: %w", err)
	}

	// Initialize git repository
	if err := initializeGitRepo(fullProjectPath); err != nil {
		return fmt.Errorf("failed to initialize git repository: %w", err)
	}

	return nil
}

func initializeGitRepo(projectLocation string) error {
	// Change to project directory and run git init
	originalDir, _ := os.Getwd()
	defer os.Chdir(originalDir)

	if err := os.Chdir(projectLocation); err != nil {
		return err
	}

	// Run git init, git add ., and git commit
	if err := runCommand("git", "init"); err != nil {
		return err
	}

	if err := runCommand("git", "add", "."); err != nil {
		return err
	}

	if err := runCommand("git", "commit", "-m", "Initial commit from hex-scaffold"); err != nil {
		return err
	}

	return nil
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	return cmd.Run()
}

func createFeature(featureName string, opts map[string]bool) error {
	// Check if we're in a Go project
	if !isGoProject() {
		return fmt.Errorf("not in a Go project directory")
	}

	// Create feature directory structure
	featureDir := filepath.Join("internal", "features", featureName)
	if err := os.MkdirAll(featureDir, 0755); err != nil {
		return fmt.Errorf("failed to create feature directory: %w", err)
	}

	// Generate feature files
	if opts["core"] {
		if err := generateCoreDomain(featureName, featureDir); err != nil {
			return fmt.Errorf("failed to generate core domain: %w", err)
		}
	}

	if opts["http"] {
		if err := generateHTTPAdapter(featureName, featureDir); err != nil {
			return fmt.Errorf("failed to generate HTTP adapter: %w", err)
		}
	}

	if opts["module"] {
		if err := generateModule(featureName, featureDir); err != nil {
			return fmt.Errorf("failed to generate module: %w", err)
		}
	}

	return nil
}

func generateCoreDomain(featureName, featureDir string) error {
	coreDir := filepath.Join(featureDir, "core")
	if err := os.MkdirAll(coreDir, 0755); err != nil {
		return err
	}

	entityName := strings.Title(featureName)

	// Generate entity.go
	entityTemplate := fmt.Sprintf(`package core

// %s represents the %s domain entity
type %s struct {
	ID   string `+"`json:\"id\"`"+`
	// Add your fields here
}

// New%s creates a new %s instance
func New%s() *%s {
	return &%s{
		ID: generateID(),
	}
}

// generateID generates a unique ID (replace with actual implementation)
func generateID() string {
	return "placeholder-id"
}`, entityName, featureName, entityName, entityName, entityName, entityName, entityName, entityName)

	if err := writeFile(filepath.Join(coreDir, "entity.go"), entityTemplate); err != nil {
		return err
	}

	// Generate port.go
	portTemplate := fmt.Sprintf(`package core

// %sRepository defines the interface for %s data access
type %sRepository interface {
	Create(%s *%s) error
	GetByID(id string) (*%s, error)
	Update(%s *%s) error
	Delete(id string) error
	List() ([]*%s, error)
}`, entityName, featureName, entityName, entityName, entityName, entityName, entityName, entityName, entityName, entityName)

	if err := writeFile(filepath.Join(coreDir, "port.go"), portTemplate); err != nil {
		return err
	}

	// Generate service.go
	serviceTemplate := fmt.Sprintf(`package core

import "context"

// %sService handles business logic for %s entities
type %sService struct {
	repo %sRepository
}

// New%sService creates a new %sService
func New%sService(repo %sRepository) *%sService {
	return &%sService{
		repo: repo,
	}
}

// Create creates a new %s
func (s *%sService) Create(ctx context.Context, %s *%s) error {
	return s.repo.Create(%s)
}

// GetByID retrieves a %s by ID
func (s *%sService) GetByID(ctx context.Context, id string) (*%s, error) {
	return s.repo.GetByID(id)
}

// Update updates a %s
func (s *%sService) Update(ctx context.Context, %s *%s) error {
	return s.repo.Update(%s)
}

// Delete deletes a %s by ID
func (s *%sService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(id)
}

// List retrieves all %s entities
func (s *%sService) List(ctx context.Context) ([]*%s, error) {
	return s.repo.List()
}`, entityName, featureName, entityName, entityName, entityName, entityName, entityName, entityName, entityName, entityName, entityName, entityName, featureName, entityName, entityName, entityName, entityName, featureName, entityName, entityName, entityName, featureName, entityName, entityName, entityName, featureName, entityName, entityName, entityName, entityName)

	if err := writeFile(filepath.Join(coreDir, "service.go"), serviceTemplate); err != nil {
		return err
	}

	return nil
}

func generateHTTPAdapter(featureName, featureDir string) error {
	httpDir := filepath.Join(featureDir, "adapters", "http")
	if err := os.MkdirAll(httpDir, 0755); err != nil {
		return err
	}

	entityName := strings.Title(featureName)

	// Generate handler.go
	handlerTemplate := fmt.Sprintf(`package http

import (
	"strconv"

	"%s/internal/features/%s/core"

	"github.com/gofiber/fiber/v2"
)

// %sHandler handles HTTP requests for %s entities
type %sHandler struct {
	service *core.%sService
}

// New%sHandler creates a new %sHandler
func New%sHandler(service *core.%sService) *%sHandler {
	return &%sHandler{
		service: service,
	}
}

// Create creates a new %s
func (h *%sHandler) Create(c *fiber.Ctx) error {
	var %s core.%s
	if err := c.BodyParser(&%s); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if err := h.service.Create(c.Context(), &%s); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(%s)
}

// GetByID retrieves a %s by ID
func (h *%sHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")

	%s, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(%s)
}

// Update updates a %s
func (h *%sHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")

	var %s core.%s
	if err := c.BodyParser(&%s); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	%g.ID = id
	if err := h.service.Update(c.Context(), &%s); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(%s)
}

// Delete deletes a %s by ID
func (h *%sHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.service.Delete(c.Context(), id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

// List retrieves all %s entities
func (h *%sHandler) List(c *fiber.Ctx) error {
	%sList, err := h.service.List(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(%sList)
}`, getGoModuleName(), featureName, entityName, featureName, entityName, entityName, entityName, entityName, entityName, entityName, entityName, entityName, entityName, featureName, entityName, featureName, strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), featureName, entityName, strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), featureName, entityName, strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), featureName, entityName, strings.ToLower(featureName), strings.ToLower(featureName))

	if err := writeFile(filepath.Join(httpDir, "handler.go"), handlerTemplate); err != nil {
		return err
	}

	return nil
}

func generateModule(featureName, featureDir string) error {
	entityName := strings.Title(featureName)
	lowerFeatureName := strings.ToLower(featureName)

	moduleTemplate := fmt.Sprintf(`package %s

import (
	"go.uber.org/fx"

	"%s/internal/features/%s/adapters/http"
	"%s/internal/features/%s/core"
)

// Module is the FX module for the %s feature
var Module = fx.Module(
	"%s",
	fx.Provide(
		core.New%sService,
		http.New%sHandler,
	),
)`, lowerFeatureName, getGoModuleName(), lowerFeatureName, getGoModuleName(), lowerFeatureName, lowerFeatureName, entityName, entityName)

	return writeFile(filepath.Join(featureDir, "module.go"), moduleTemplate)
}

// Helper functions
func getTemplateDirectory() string {
	// Check if we can find the go-hex template in the current directory
	if _, err := os.Stat("go-hex"); err == nil {
		return "go-hex"
	}

	// Check if we're in the template directory ourselves
	if _, err := os.Stat("go.mod"); err == nil {
		if content, err := os.ReadFile("go.mod"); err == nil {
			if strings.Contains(string(content), "go-hex") {
				return "."
			}
		}
	}

	// Check environment variable
	if env := os.Getenv("GO_PROJECT_TEMPLATES"); env != "" {
		return filepath.Join(env, "go-hex")
	}

	// Default to current directory ../go-hex
	return "../go-hex"
}

func getGoModulePath(projectName string) string {
	// For now, return a sensible default
	return fmt.Sprintf("github.com/yourusername/%s", projectName)
}

func getGoModuleName() string {
	// Read go.mod to get module name
	if content, err := os.ReadFile("go.mod"); err == nil {
		scanner := bufio.NewScanner(strings.NewReader(string(content)))
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if strings.HasPrefix(line, "module ") {
				return strings.TrimPrefix(line, "module ")
			}
		}
	}
	return "github.com/yourusername/project"
}

func isGoProject() bool {
	_, err := os.Stat("go.mod")
	return err == nil
}

func copyDirectory(src, dst, projectName, goModulePath string) error {
	return filepath.Walk(src, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		dstPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(dstPath, info.Mode())
		}

		// Copy file
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		// Replace template variables
		contentStr := string(content)
		contentStr = strings.ReplaceAll(contentStr, "github.com/sideDesert/go-hex", goModulePath)
		contentStr = strings.ReplaceAll(contentStr, "go-hex", projectName)

		return writeFile(dstPath, contentStr)
	})
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}