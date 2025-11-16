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
	// First try to copy from template if it exists
	templateDir := getTemplateDirectory()
	if templateDir != "" {
		// Check if template has a feature directory with examples
		templateFeatureDir := filepath.Join(templateDir, "internal", "features")
		if templates, err := os.ReadDir(templateFeatureDir); err == nil && len(templates) > 0 {
			// Find the first feature template to copy structure from
			templateExample := templates[0].Name()
			templateExampleDir := filepath.Join(templateFeatureDir, templateExample)

			// Copy core directory structure from template
			templateCoreDir := filepath.Join(templateExampleDir, "core")
			if _, err := os.Stat(templateCoreDir); err == nil {
				return copyFeatureTemplate(templateCoreDir, featureDir, featureName)
			}
		}
	}

	// Fallback to generated templates if template doesn't exist
	return generateCoreDomainFallback(featureName, featureDir)
}

func generateHTTPAdapter(featureName, featureDir string) error {
	// First try to copy from template if it exists
	templateDir := getTemplateDirectory()
	if templateDir != "" {
		// Check if template has a feature directory with examples
		templateFeatureDir := filepath.Join(templateDir, "internal", "features")
		if templates, err := os.ReadDir(templateFeatureDir); err == nil && len(templates) > 0 {
			// Find the first feature template to copy structure from
			templateExample := templates[0].Name()
			templateExampleDir := filepath.Join(templateFeatureDir, templateExample)

			// Copy adapters/http directory structure from template
			templateHTTPDir := filepath.Join(templateExampleDir, "adapters", "http")
			if _, err := os.Stat(templateHTTPDir); err == nil {
				httpDir := filepath.Join(featureDir, "adapters", "http")
				return copyFeatureTemplate(templateHTTPDir, httpDir, featureName)
			}
		}
	}

	// Fallback to generated templates if template doesn't exist
	return generateHTTPAdapterFallback(featureName, featureDir)
}

// generateHTTPAdapterFallback generates HTTP adapter files when template is not available
func generateHTTPAdapterFallback(featureName, featureDir string) error {
	entityName := strings.Title(featureName)
	httpDir := filepath.Join(featureDir, "adapters", "http")
	if err := os.MkdirAll(httpDir, 0755); err != nil {
		return err
	}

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

	%s.ID = id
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
}`, getGoModuleName(), featureName, entityName, featureName, entityName, entityName, entityName, entityName, entityName, entityName, entityName, entityName, entityName, featureName, entityName, featureName, strings.ToLower(featureName), entityName, strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), featureName, entityName, strings.ToLower(featureName), entityName, strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), featureName, entityName, strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName), strings.ToLower(featureName))

	if err := writeFile(filepath.Join(httpDir, "handler.go"), handlerTemplate); err != nil {
		return err
	}

	return nil
}

func generateModule(featureName, featureDir string) error {
	// First try to copy from template if it exists
	templateDir := getTemplateDirectory()
	if templateDir != "" {
		// Check if template has a feature directory with examples
		templateFeatureDir := filepath.Join(templateDir, "internal", "features")
		if templates, err := os.ReadDir(templateFeatureDir); err == nil && len(templates) > 0 {
			// Find the first feature template to copy structure from
			templateExample := templates[0].Name()
			templateExampleDir := filepath.Join(templateFeatureDir, templateExample)

			// Copy module.go from template
			templateModuleFile := filepath.Join(templateExampleDir, "module.go")
			if _, err := os.Stat(templateModuleFile); err == nil {
				return copyFeatureTemplate(templateModuleFile, filepath.Join(featureDir, "module.go"), featureName)
			}
		}
	}

	// Fallback to generated templates if template doesn't exist
	return generateModuleFallback(featureName, featureDir)
}

// generateModuleFallback generates module file when template is not available
func generateModuleFallback(featureName, featureDir string) error {
	entityName := strings.Title(featureName)
	lowerFeatureName := strings.ToLower(featureName)

	moduleTemplate := fmt.Sprintf(`package %s

import (
	httpAdapter "%s/internal/features/%s/adapters/http"
	"%s/internal/features/%s/core"
	"go.uber.org/fx"
)

// Module is the FX module for the %s feature
var Module = fx.Module(
	"%s",
	fx.Provide(
		core.New%sService,
		httpAdapter.New%sHandler,
	),
)`, lowerFeatureName, getGoModuleName(), lowerFeatureName, getGoModuleName(), lowerFeatureName, lowerFeatureName, entityName, entityName)

	return writeFile(filepath.Join(featureDir, "module.go"), moduleTemplate)
}

// Helper functions
func getTemplateDirectory() string {
	// Priority 1: Always prefer the development template directory
	devTemplate := "/home/siddarth/dev/template/go-hex"
	if _, err := os.Stat(devTemplate); err == nil {
		return devTemplate
	}

	// Priority 2: Check environment variable for custom template path
	if env := os.Getenv("GO_PROJECT_TEMPLATES"); env != "" {
		templateDir := filepath.Join(env, "go-hex")
		if _, err := os.Stat(templateDir); err == nil {
			return templateDir
		}
	}

	// Priority 3: Get the directory where the binary is located
	execPath, err := os.Executable()
	if err == nil {
		binDir := filepath.Dir(execPath)
		templateDir := filepath.Join(binDir, "..", "go-hex")
		if _, err := os.Stat(templateDir); err == nil {
			return templateDir
		}
	}

	// Priority 4: Check if we can find the go-hex template in the current directory
	if _, err := os.Stat("go-hex"); err == nil {
		return "go-hex"
	}

	// Priority 5: Check if we're in the template directory ourselves
	if _, err := os.Stat("go.mod"); err == nil {
		if content, err := os.ReadFile("go.mod"); err == nil {
			if strings.Contains(string(content), "go-hex") {
				return "."
			}
		}
	}

	return ""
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

// copyFeatureTemplate copies template files from source to destination with variable replacement
func copyFeatureTemplate(templateSrcDir, featureDestDir, featureName string) error {
	entityName := strings.Title(featureName)
	lowerFeatureName := strings.ToLower(featureName)

	return filepath.Walk(templateSrcDir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(templateSrcDir, path)
		if err != nil {
			return err
		}

		destPath := filepath.Join(featureDestDir, relPath)

		if info.IsDir() {
			return os.MkdirAll(destPath, info.Mode())
		}

		// Copy file and replace template variables
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		// Replace template variables
		contentStr := string(content)
		contentStr = strings.ReplaceAll(contentStr, "github.com/sideDesert/go-hex", getGoModuleName())
		contentStr = strings.ReplaceAll(contentStr, "User", entityName)
		contentStr = strings.ReplaceAll(contentStr, "user", lowerFeatureName)

		return writeFile(destPath, contentStr)
	})
}

// generateCoreDomainFallback generates core domain files when template is not available
func generateCoreDomainFallback(featureName, featureDir string) error {
	entityName := strings.Title(featureName)
	lowerFeatureName := strings.ToLower(featureName)

	// Create core directory
	coreDir := filepath.Join(featureDir, "core")
	if err := os.MkdirAll(coreDir, 0755); err != nil {
		return err
	}

	// Generate entity.go
	entityTemplate := fmt.Sprintf(`package core

type %s struct {
	ID    string `+"`json:\"id\"`"+`
	Name  string `+"`json:\"name\"`"+`
	Email string `+"`json:\"email\"`"+`
}`, entityName)

	if err := writeFile(filepath.Join(coreDir, "entity.go"), entityTemplate); err != nil {
		return err
	}

	// Generate service.go
	serviceTemplate := fmt.Sprintf(`package core

type %sService struct {
	repo %sRepository
}

func New%sService(repo %sRepository) *%sService {
	return &%sService{repo}
}

func (s *%sService) Create(ctx context.Context, %s *%s) error {
	return s.repo.Create(%s)
}

func (s *%sService) GetByID(ctx context.Context, id string) (*%s, error) {
	return s.repo.GetByID(id)
}

func (s *%sService) Update(ctx context.Context, %s *%s) error {
	return s.repo.Update(%s)
}

func (s *%sService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(id)
}

func (s *%sService) List(ctx context.Context) ([]*%s, error) {
	return s.repo.List()
}`, entityName, entityName, entityName, entityName, entityName, entityName, entityName, lowerFeatureName, entityName, lowerFeatureName, entityName, entityName, entityName, lowerFeatureName, entityName, lowerFeatureName, entityName, lowerFeatureName, entityName, entityName, entityName)

	if err := writeFile(filepath.Join(coreDir, "service.go"), serviceTemplate); err != nil {
		return err
	}

	// Generate port.go
	portTemplate := fmt.Sprintf(`package core

type %sRepository interface {
	Create(%s *%s) error
	GetByID(id string) (*%s, error)
	Update(%s *%s) error
	Delete(id string) error
	List() ([]*%s, error)
}`, entityName, lowerFeatureName, entityName, entityName, lowerFeatureName, entityName, entityName)

	return writeFile(filepath.Join(coreDir, "port.go"), portTemplate)
}

