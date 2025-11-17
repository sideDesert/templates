package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "project":
			// Quick project creation
			createProjectQuick()
		case "feature":
			// Quick feature creation
			createFeatureQuick()
		default:
			fmt.Println("Unknown command. Run 'hex-scaffold' for interactive mode.")
		}
		return
	}

	// Default: interactive mode
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func createProjectQuick() {
	// Check if user has configured GitHub username
	config, firstTime, _ := loadConfig()
	if firstTime || config.GitHubUsername == "" {
		fmt.Println("[ERROR] GitHub username not configured!")
		fmt.Println("Please run 'hex-scaffold' without arguments to set up your GitHub username first.")
		os.Exit(1)
		return
	}

	if len(os.Args) < 3 {
		fmt.Println("Usage: hex-scaffold project <project-name> [path]")
		fmt.Println("\nExample:")
		fmt.Println("  hex-scaffold project my-app")
		fmt.Println("  hex-scaffold project my-app /home/user/projects")
		os.Exit(1)
		return
	}

	projectName := os.Args[2]

	defaultPath := os.Getenv("GO_PROJECT_TEMPLATES")
	if defaultPath == "" {
		defaultPath = filepath.Join(os.Getenv("HOME"), "dev", "projects")
	}

	projectPath := defaultPath
	if len(os.Args) > 3 {
		projectPath = os.Args[3]
	}

	fmt.Printf("[*] Creating project '%s'...\n", projectName)
	fmt.Printf("[*] Path: %s\n", projectPath)
	fmt.Printf("[*] Full location: %s\n", filepath.Join(projectPath, projectName))

	if err := createProjectAtPath(projectName, projectPath); err != nil {
		fmt.Printf("[ERROR] %v\n", err)
		os.Exit(1)
		return
	}

	fmt.Println("[SUCCESS] Project created successfully!")
	fmt.Printf("[INFO] Run 'cd %s' to start coding!\n", filepath.Join(projectPath, projectName))
}

func createFeatureQuick() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: hex-scaffold feature <feature-name> [--options]")
		fmt.Println("\nExample:")
		fmt.Println("  hex-scaffold feature product")
		fmt.Println("  hex-scaffold feature user --core,http,module")
		os.Exit(1)
		return
	}

	featureName := os.Args[2]

	// Default options - create everything
	opts := map[string]bool{
		"core":   true,
		"http":   true,
		"module": true,
	}

	// Parse options if provided
	for i := 3; i < len(os.Args); i++ {
		if strings.HasPrefix(os.Args[i], "--") {
			options := strings.TrimPrefix(os.Args[i], "--")
			// Reset all to false first
			for key := range opts {
				opts[key] = false
			}
			// Enable specified options
			parts := strings.Split(options, ",")
			for _, part := range parts {
				part = strings.TrimSpace(part)
				if _, exists := opts[part]; exists {
					opts[part] = true
				}
			}
		}
	}

	fmt.Printf("[*] Creating feature '%s'...\n", featureName)
	var enabled []string
	for key, val := range opts {
		if val {
			enabled = append(enabled, key)
		}
	}
	fmt.Printf("[*] Generating: %s\n", strings.Join(enabled, ", "))

	if err := createFeature(featureName, opts); err != nil {
		fmt.Printf("[ERROR] %v\n", err)
		os.Exit(1)
		return
	}

	fmt.Println("[SUCCESS] Feature created successfully!")
	fmt.Printf("[INFO] Don't forget to register the module in your main.go!\n")
}

// ASCII Art for the CLI
const asciiArt = `
 █████   █████                     
▒▒███   ▒▒███                      
 ▒███    ▒███   ██████  █████ █████
 ▒███████████  ███▒▒███▒▒███ ▒▒███ 
 ▒███▒▒▒▒▒███ ▒███████  ▒▒▒█████▒  
 ▒███    ▒███ ▒███▒▒▒    ███▒▒▒███ 
 █████   █████▒▒██████  █████ █████
▒▒▒▒▒   ▒▒▒▒▒  ▒▒▒▒▒▒  ▒▒▒▒▒ ▒▒▒▒▒ 
                                   
⬡ GO PROJECT SCAFFOLDER ⬡
`

func printASCIIArt() {
	lines := strings.Split(strings.TrimSpace(asciiArt), "\n")
	for _, line := range lines {
		fmt.Println(line)
	}
	fmt.Println()
}

// Update the model to handle async operations
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case createProjectMsg:
		return m.handleCreateProject(msg)

	case creationCompleteMsg:
		if msg.success {
			fmt.Println(successStyle.Render("[SUCCESS] " + msg.msg))
		} else {
			fmt.Printf("[ERROR] %s\n", msg.msg)
		}
		m.state = menuState
		return m, tea.Quit

	case tea.KeyMsg:
		switch m.state {
		case menuState:
			switch msg.Type {
			case tea.KeyUp:
				if m.selected > 0 {
					m.selected--
				}
			case tea.KeyDown:
				if m.selected < len(m.choices)-1 {
					m.selected++
				}
			case tea.KeyEnter:
				switch m.selected {
				case 0:
					m.state = projectState
					m.projectInput.Focus()
					return m, textinput.Blink
				case 1:
					m.state = featureState
					m.featureInput.Focus()
					return m, textinput.Blink
				case 2:
					m.state = changeUsernameState
					m.usernameInput.Focus()
					m.usernameInput.SetValue("")
					return m, textinput.Blink
				case 3:
					return m, tea.Quit
				}
			case tea.KeyCtrlC, tea.KeyEsc:
				return m, tea.Quit
			}

		case projectState:
			switch msg.Type {
			case tea.KeyEnter:
				if m.projectInput.Value() != "" && m.pathInput.Value() != "" {
					m.state = creatingState
					projectName := m.projectInput.Value()
					projectPath := m.pathInput.Value()
					return m, func() tea.Msg {
						err := createProjectAtPath(projectName, projectPath)
						if err != nil {
							return creationCompleteMsg{success: false, msg: err.Error()}
						}
						fullPath := filepath.Join(projectPath, projectName)
						return creationCompleteMsg{
							success: true,
							msg:     fmt.Sprintf("Project '%s' created successfully at %s!", projectName, fullPath),
						}
					}
				}
			case tea.KeyTab:
				if m.projectInput.Focused() {
					m.projectInput.Blur()
					m.pathInput.Focus()
				} else {
					m.pathInput.Blur()
					m.projectInput.Focus()
				}
				return m, textinput.Blink
			case tea.KeyCtrlC, tea.KeyEsc:
				m.state = menuState
				m.projectInput.Blur()
				m.pathInput.Blur()
			default:
				var cmd tea.Cmd
				if m.projectInput.Focused() {
					m.projectInput, cmd = m.projectInput.Update(msg)
				} else {
					m.pathInput, cmd = m.pathInput.Update(msg)
				}
				return m, cmd
			}

		case featureState:
			switch msg.Type {
			case tea.KeyEnter:
				if m.featureInput.Value() != "" {
					m.state = creatingState
					featureName := m.featureInput.Value()
					opts := map[string]bool{
						"core":   m.coreOption,
						"http":   m.httpOption,
						"module": m.moduleOption,
					}
					return m, func() tea.Msg {
						err := createFeature(featureName, opts)
						if err != nil {
							return creationCompleteMsg{success: false, msg: err.Error()}
						}
						return creationCompleteMsg{
							success: true,
							msg:     fmt.Sprintf("Feature '%s' created successfully!", featureName),
						}
					}
				}
			case tea.KeyCtrlC, tea.KeyEsc:
				m.state = menuState
				m.featureInput.Blur()
			default:
				// Handle number keys for toggling options
				if msg.String() == "1" {
					m.coreOption = !m.coreOption
					return m, nil
				} else if msg.String() == "2" {
					m.httpOption = !m.httpOption
					return m, nil
				} else if msg.String() == "3" {
					m.moduleOption = !m.moduleOption
					return m, nil
				}

				var cmd tea.Cmd
				if m.featureInput.Focused() {
					m.featureInput, cmd = m.featureInput.Update(msg)
				}
				return m, cmd
			}

		case usernameState:
			switch msg.Type {
			case tea.KeyEnter:
				username := m.usernameInput.Value()
				if username != "" {
					m.config.GitHubUsername = username
					if err := saveConfig(m.config); err != nil {
						fmt.Printf("Error saving config: %v\n", err)
						return m, tea.Quit
					}
					m.usernameInput.Blur()
					m.state = menuState
					m.projectInput.Focus()
				}
			case tea.KeyCtrlC, tea.KeyEsc:
				return m, tea.Quit
			default:
				var cmd tea.Cmd
				m.usernameInput, cmd = m.usernameInput.Update(msg)
				return m, cmd
			}

		case changeUsernameState:
			switch msg.Type {
			case tea.KeyEnter:
				username := m.usernameInput.Value()
				if username != "" {
					m.config.GitHubUsername = username
					if err := saveConfig(m.config); err != nil {
						fmt.Printf("Error saving config: %v\n", err)
						return m, tea.Quit
					}
					m.usernameInput.Blur()
					m.state = menuState
				}
			case tea.KeyCtrlC, tea.KeyEsc:
				m.usernameInput.Blur()
				m.state = menuState
			default:
				var cmd tea.Cmd
				m.usernameInput, cmd = m.usernameInput.Update(msg)
				return m, cmd
			}
		}
	}

	return m, cmd
}

