package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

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

	// Save current working directory
	originalDir, _ := os.Getwd()
	defer os.Chdir(originalDir)

	// Create feature directory structure
	// feature name will be hyphenated
	featureDir := filepath.Join("internal", "features", featureName)
	if err := os.MkdirAll(featureDir, 0755); err != nil {
		return fmt.Errorf("failed to create feature directory: %w", err)
	}

	moduleFilePath := filepath.Join("internal", "features", "module.go")
	modifyFeatureModuleFile(moduleFilePath, featureName)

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
	data := struct {
		ModuleName  string
		FeatureName string
		EntityName  string
		VarName     string
	}{
		ModuleName:  getGoModuleName(),
		FeatureName: featureName,
		EntityName:  Capitalize(featureName),
		VarName:     strings.ToLower(featureName),
	}

	httpDir := filepath.Join(featureDir, "adapters", "http")
	if err := os.MkdirAll(httpDir, 0755); err != nil {
		return err
	}

	// -------------------------
	// Handler Template
	// -------------------------
	const httpHandlerTemplate = `package http

import (
	"{{.ModuleName}}/internal/features/{{.FeatureName}}/core"
	"github.com/gofiber/fiber/v2"
)

type {{.EntityName}}Handler struct {
	service *core.{{.EntityName}}Service
}

func New{{.EntityName}}Handler(service *core.{{.EntityName}}Service) *{{.EntityName}}Handler {
	return &{{.EntityName}}Handler{service: service}
}

func (h *{{.EntityName}}Handler) Create(c *fiber.Ctx) error {
	var {{.VarName}} core.{{.EntityName}}
	if err := c.BodyParser(&{{.VarName}}); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if err := h.service.Create(c.Context(), &{{.VarName}}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON({{.VarName}})
}

func (h *{{.EntityName}}Handler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	{{.VarName}}, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON({{.VarName}})
}

func (h *{{.EntityName}}Handler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var {{.VarName}} core.{{.EntityName}}
	if err := c.BodyParser(&{{.VarName}}); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	{{.VarName}}.ID = id
	if err := h.service.Update(c.Context(), &{{.VarName}}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON({{.VarName}})
}

func (h *{{.EntityName}}Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.service.Delete(c.Context(), id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h *{{.EntityName}}Handler) List(c *fiber.Ctx) error {
	{{.VarName}}List, err := h.service.List(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON({{.VarName}}List)
}
`

	// Write handler.go
	tmplHandler, err := template.New("httpHandler").Parse(httpHandlerTemplate)
	if err != nil {
		return err
	}
	handlerFile := filepath.Join(httpDir, "handler.go")
	f1, err := os.Create(handlerFile)
	if err != nil {
		return err
	}
	if err := tmplHandler.Execute(f1, data); err != nil {
		return err
	}
	f1.Close()

	// -------------------------
	// Routes Template
	// -------------------------
	const httpRoutesTemplate = `package http

import (
	pkgHttp "{{.ModuleName}}/internal/pkg/http"
)

func Routes(h *{{.EntityName}}Handler) pkgHttp.RouteMap {
	return pkgHttp.RouteMap{
		"POST /{{.FeatureName}}":       h.Create,
		"GET /{{.FeatureName}}/:id":    h.GetByID,
		"PUT /{{.FeatureName}}/:id":    h.Update,
		"DELETE /{{.FeatureName}}/:id": h.Delete,
		"GET /{{.FeatureName}}":        h.List,
	}
}
`

	// Write routes.go
	tmplRoutes, err := template.New("httpRoutes").Parse(httpRoutesTemplate)
	if err != nil {
		return err
	}
	routesFile := filepath.Join(httpDir, "routes.go")
	f2, err := os.Create(routesFile)
	if err != nil {
		return err
	}
	defer f2.Close()

	return tmplRoutes.Execute(f2, data)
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

const moduleTemplate = `package {{.LowerName}}

import (
	httpAdapter "{{.Module}}/internal/features/{{.LowerName}}/adapters/http"
	"{{.Module}}/internal/features/{{.LowerName}}/core"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"{{.EntityName}}",
	fx.Provide(
		core.New{{.EntityName}}Service,
		// Adapters
		httpAdapter.New{{.EntityName}}Handler,
		// Routes
		fx.Annotate(
			httpAdapter.Routes,
			fx.ResultTags(` + "`group:\\\"routes\\\"`" + `),
		),
	),
)
`

// generateModuleFallback generates module file when template is not available
func generateModuleFallback(featureName, featureDir string) error {
	data := struct {
		Module     string
		LowerName  string
		EntityName string
	}{
		Module:     getGoModuleName(),
		LowerName:  strings.ToLower(featureName),
		EntityName: Capitalize(featureName),
	}

	tmpl, err := template.New("module").Parse(moduleTemplate)
	if err != nil {
		return err
	}

	filePath := filepath.Join(featureDir, "module.go")
	f, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	return tmpl.Execute(f, data)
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
	// Try to get username from config first
	config, _, err := loadConfig()
	if err == nil && config.GitHubUsername != "" {
		return fmt.Sprintf("github.com/%s/%s", config.GitHubUsername, projectName)
	}

	// Fallback to default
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

		// Replace config.toml variables
		contentStr = strings.ReplaceAll(contentStr, "my-app", projectName)

		return writeFile(dstPath, contentStr)
	})
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

// copyFeatureTemplate copies template files from source to destination with variable replacement
func copyFeatureTemplate(templateSrcDir, featureDestDir, featureName string) error {
	entityName := Capitalize(featureName)
	lowerFeatureName := strings.ToLower(featureName)

	// Get the correct module name for the current project
	moduleName := getGoModuleName()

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
		contentStr = strings.ReplaceAll(contentStr, "github.com/sideDesert/go-hex", moduleName)
		contentStr = strings.ReplaceAll(contentStr, "User", entityName)
		contentStr = strings.ReplaceAll(contentStr, "user", lowerFeatureName)

		return writeFile(destPath, contentStr)
	})
}

func modifyFeatureModuleContent(content string, featureName string) string {
	re := regexp.MustCompile(`\)\s*$`)
	locs := re.FindAllStringIndex(content, -1)
	updated := ""
	if len(locs) > 0 {
		li := locs[len(locs)-1]
		front := content[:li[0]]
		// DO NOT TOUCH THIS
		back := `	%s.Module,
)`
		updated = front + fmt.Sprintf(back, featureName) + content[li[1]:]
	}

	re = regexp.MustCompile(`.*/internal/features/.*`)

	locs = re.FindAllStringIndex(updated, -1)
	if len(locs) > 0 {
		li := locs[len(locs)-1]
		sample := updated[li[0]:li[1]]
		parts := strings.Split(sample, "/")
		parts[len(parts)-1] = featureName
		addition := strings.Join(parts, "/")

		front := updated[:li[1]]
		back := updated[li[1]:]
		// Black Magic
		updated2 := front + fmt.Sprintf("\n%s\"", addition) + back
		return updated2
	} else {
		return updated
	}

	return ""

}

func modifyFeatureModuleFile(filePath, featureName string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	content := string(data)
	updated := modifyFeatureModuleContent(content, featureName)
	return writeFile(filePath, updated)
}

// generateCoreDomainFallback generates core domain files when template is not available
func generateCoreDomainFallback(featureName, featureDir string) error {
	entityName := Capitalize(featureName)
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
import (
	"context"
)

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
}`, entityName, entityName, entityName, entityName, entityName, entityName, entityName, lowerFeatureName, entityName, lowerFeatureName, entityName, entityName, entityName, lowerFeatureName, entityName, lowerFeatureName, entityName, entityName, entityName)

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
