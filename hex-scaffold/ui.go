package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EE6FF8")).
			Bold(true)

	labelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#DFDFDF"))

	pathStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#B794F6")).
			Faint(true)

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575")).
			Bold(true)
)

type state int

const (
	menuState state = iota
	projectState
	featureState
	creatingState
	usernameState
	changeUsernameState
)

// Config holds user preferences
type Config struct {
	GitHubUsername string `json:"github_username"`
}

type model struct {
	state         state
	choices       []string
	selected      int
	projectInput  textinput.Model
	pathInput     textinput.Model
	featureInput  textinput.Model
	usernameInput textinput.Model
	config        Config
	firstTime     bool
	coreOption    bool
	httpOption    bool
	moduleOption  bool
	width         int
	height        int
}

// getConfigPath returns the path to the config file
func getConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".hex-scaffold.json")
}

// loadConfig loads the user configuration
func loadConfig() (Config, bool, error) {
	configPath := getConfigPath()

	// Check if config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return Config{}, true, nil // First time setup
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, false, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, false, err
	}

	return config, false, nil
}

// saveConfig saves the user configuration
func saveConfig(config Config) error {
	configPath := getConfigPath()
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

func initialModel() model {
	// Load configuration
	config, firstTime, _ := loadConfig()

	ti := textinput.New()
	ti.Placeholder = "my-awesome-project"
	ti.Focus()
	ti.CharLimit = 50
	ti.Width = 30

	defaultPath := os.Getenv("GO_PROJECT_TEMPLATES")
	if defaultPath == "" {
		defaultPath = filepath.Join(os.Getenv("HOME"), "dev", "projects")
	}

	pi := textinput.New()
	pi.Placeholder = defaultPath
	pi.SetValue(defaultPath)
	pi.CharLimit = 100
	pi.Width = 50

	fi := textinput.New()
	fi.Placeholder = "user"
	fi.Focus()
	fi.CharLimit = 30
	fi.Width = 30

	ui := textinput.New()
	ui.Placeholder = "your-username"
	ui.CharLimit = 50
	ui.Width = 30

	// Set initial state based on whether this is first time setup
	initialState := menuState
	if firstTime || config.GitHubUsername == "" {
		initialState = usernameState
		ui.Focus()
	}

	return model{
		state:         initialState,
		choices:       []string{"New Project from Template", "New Feature", "Change GitHub Username", "Exit"},
		selected:      0,
		projectInput:  ti,
		pathInput:     pi,
		featureInput:  fi,
		usernameInput: ui,
		config:        config,
		firstTime:     firstTime,
		coreOption:    true,
		httpOption:    true,
		moduleOption:  true,
		width:         80,
		height:        24,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) View() string {
	switch m.state {
	case menuState:
		return m.menuView()
	case projectState:
		return m.projectView()
	case featureState:
		return m.featureView()
	case creatingState:
		return m.creatingView()
	case usernameState:
		return m.usernameView()
	case changeUsernameState:
		return m.changeUsernameView()
	default:
		return ""
	}
}

func (m model) menuView() string {
	version := GetBuild()
	content := asciiArt + "v" + version + "\n\n"

	content += "What would you like to create?\n\n"

	for i, choice := range m.choices {
		cursor := " "
		if m.selected == i {
			cursor = "❯"
			choice = selectedStyle.Render(choice)
		}
		content += fmt.Sprintf("%s %s\n", cursor, choice)
	}

	return content
}

func (m model) projectView() string {
	content := titleStyle.Render("[NEW PROJECT]") + "\n\n"

	content += labelStyle.Render("Project Name:")
	content += "\n" + m.projectInput.View() + "\n\n"

	content += labelStyle.Render("Project Path:")
	content += "\n" + m.pathInput.View() + "\n\n"

	// Show the full path if we have inputs
	projectName := m.projectInput.Value()
	projectPath := m.pathInput.Value()
	if projectName != "" && projectPath != "" {
		fullPath := filepath.Join(projectPath, projectName)
		content += pathStyle.Render(fmt.Sprintf("Project will be created at: %s", fullPath)) + "\n\n"
	}

	content += labelStyle.Render("Press Enter to create • Tab to switch fields • Esc to go back")

	return content
}

func (m model) creatingView() string {
	return titleStyle.Render("[CREATING...]") + "\n\n" +
		successStyle.Render("Your project is being created...")
}

// Messages for async operations
type createProjectMsg struct {
	name     string
	location string
}

type creationCompleteMsg struct {
	success bool
	msg     string
}

func (m model) featureView() string {
	content := titleStyle.Render("[NEW FEATURE]") + "\n\n"

	content += labelStyle.Render("Feature Name:")
	content += "\n" + m.featureInput.View() + "\n\n"

	content += labelStyle.Render("Components to generate:")

	// Core option
	coreCursor := "☐"
	if m.coreOption {
		coreCursor = "☒"
	}
	content += fmt.Sprintf("\n%s Core domain (entity, repository, service)", coreCursor)

	// HTTP option
	httpCursor := "☐"
	if m.httpOption {
		httpCursor = "☒"
	}
	content += fmt.Sprintf("\n%s HTTP adapter (handler, routes)", httpCursor)

	// Module option
	moduleCursor := "☐"
	if m.moduleOption {
		moduleCursor = "☒"
	}
	content += fmt.Sprintf("\n%s FX module (dependency injection)", moduleCursor)

	content += "\n\n" + labelStyle.Render("Press Enter to create • 1-3 to toggle options • Esc to go back")

	return content
}

func (m model) usernameView() string {
	content := titleStyle.Render("[WELCOME TO HEX-SCAFFOLD]") + "\n\n"

	if m.firstTime {
		content += "Let's set up your workspace! First, I need to know your GitHub username.\n\n"
	} else {
		content += "I need to know your GitHub username to generate projects correctly.\n\n"
	}

	content += labelStyle.Render("GitHub Username:")
	content += "\n" + m.usernameInput.View() + "\n\n"

	content += pathStyle.Render("This will be used for Go module paths (e.g., github.com/username/project)") + "\n\n"

	content += labelStyle.Render("Press Enter to continue")

	return content
}

func (m model) changeUsernameView() string {
	content := titleStyle.Render("[CHANGE GITHUB USERNAME]") + "\n\n"

	content += fmt.Sprintf("Current username: %s\n\n",
		labelStyle.Render(m.config.GitHubUsername))

	content += labelStyle.Render("New GitHub Username:")
	content += "\n" + m.usernameInput.View() + "\n\n"

	content += pathStyle.Render("This will update Go module paths for new projects") + "\n\n"

	content += labelStyle.Render("Press Enter to save • Esc to cancel")

	return content
}

func getProjectLocation(name string) string {
	location := os.Getenv("GO_PROJECT_TEMPLATES")
	if location == "" {
		location = filepath.Join(os.Getenv("HOME"), "dev", "projects")
	}
	return filepath.Join(location, name)
}
