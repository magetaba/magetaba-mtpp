package menu

import (
	"fmt"
	"os"
	"strconv"

	"github.com/fatih/color"
	"github.com/manifoldco/promptui"
	"github.com/magetaba/mtpp/internal/utils"
	"github.com/magetaba/mtpp/pkg/proxy"
)

var (
	cyan   = color.New(color.FgCyan, color.Bold)
	green  = color.New(color.FgGreen, color.Bold)
	yellow = color.New(color.FgYellow, color.Bold)
	red    = color.New(color.FgRed, color.Bold)
)

type MenuItem struct {
	Label string
	Value string
}

func ShowMainMenu() {
	for {
		clearScreen()
		printBanner()

		items := []MenuItem{
			{Label: "Install MTProto Proxy", Value: "install"},
			{Label: "Configure Obfuscation / FakeTLS", Value: "obfuscation"},
			{Label: "Set Domain Fronting", Value: "domain"},
			{Label: "Setting Sponsored Channel", Value: "sponsor"},
			{Label: "Start Service", Value: "start"},
			{Label: "Stop Service", Value: "stop"},
			{Label: "Restart Service", Value: "restart"},
			{Label: "Service Status", Value: "status"},
			{Label: "Update Proxy", Value: "update"},
			{Label: "Uninstall", Value: "uninstall"},
			{Label: "Exit", Value: "exit"},
		}

		templates := &promptui.SelectTemplates{
			Label:    "{{ . }}",
			Active:   "\U0001F449 {{ .Label | cyan }}",
			Inactive: "  {{ .Label | white }}",
			Selected: "\U00002714 {{ .Label | green }}",
		}

		prompt := promptui.Select{
			Label:     cyan.Sprint("Select an option"),
			Items:     items,
			Templates: templates,
			Size:      11,
		}

		idx, _, err := prompt.Run()
		if err != nil {
			red.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		handleMenuSelection(items[idx].Value)
	}
}

func printBanner() {
	cyan.Println("╔════════════════════════════════════════════════════════╗")
	cyan.Println("║                                                        ║")
	cyan.Println("║          MTProto Proxy Installer & Manager            ║")
	cyan.Println("║                                                        ║")
	cyan.Println("║     Enhanced with Obfuscation & FakeTLS Support       ║")
	cyan.Println("║                                                        ║")
	cyan.Println("╚════════════════════════════════════════════════════════╝")
	fmt.Println()
}

func handleMenuSelection(value string) {
	switch value {
	case "install":
		handleInstall()
	case "obfuscation":
		handleObfuscation()
	case "domain":
		handleDomainFronting()
	case "sponsor":
		handleSponsoredChannel()
	case "start":
		handleStart()
	case "stop":
		handleStop()
	case "restart":
		handleRestart()
	case "status":
		handleStatus()
	case "update":
		handleUpdate()
	case "uninstall":
		handleUninstall()
	case "exit":
		green.Println("\nThank you for using MTProto Proxy Manager!")
		os.Exit(0)
	}
}

func handleInstall() {
	yellow.Println("\n==> Starting installation process...")
	
	mgr, err := getProxyManager()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return
	}

	// Check if already installed
	if mgr.IsInstalled() {
		yellow.Println("MTProxy is already installed!")
		pressEnterToContinue()
		return
	}

	// Collect installation parameters
	if !collectInstallationParams(mgr) {
		return
	}

	// Perform installation
	if err := mgr.Install(); err != nil {
		red.Printf("Installation failed: %v\n", err)
		pressEnterToContinue()
		return
	}

	green.Println("\n✓ Installation completed successfully!")
	pressEnterToContinue()
}

func handleObfuscation() {
	yellow.Println("\n==> Configuring obfuscation and FakeTLS...")
	
	mgr, err := getProxyManager()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return
	}

	if !mgr.IsInstalled() {
		yellow.Println("Please install MTProxy first!")
		pressEnterToContinue()
		return
	}

	collectObfuscationSettings(mgr)
	pressEnterToContinue()
}

func handleDomainFronting() {
	yellow.Println("\n==> Setting up domain fronting...")
	
	mgr, err := getProxyManager()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return
	}

	if !mgr.IsInstalled() {
		yellow.Println("Please install MTProxy first!")
		pressEnterToContinue()
		return
	}

	collectDomainSettings(mgr)
	pressEnterToContinue()
}

func handleSponsoredChannel() {
	yellow.Println("\n==> Setting sponsored channel...")
	
	mgr, err := getProxyManager()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return
	}

	if !mgr.IsInstalled() {
		yellow.Println("Please install MTProxy first!")
		pressEnterToContinue()
		return
	}

	prompt := promptui.Prompt{
		Label: "Enter proxy tag from @MTProxybot",
	}

	tag, err := prompt.Run()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return
	}

	mgr.Config.ProxyTag = tag
	if err := mgr.Config.Save(mgr.Config.ConfigDir + "/config.yaml"); err != nil {
		red.Printf("Failed to save config: %v\n", err)
	} else {
		green.Println("✓ Proxy tag saved successfully!")
	}

	pressEnterToContinue()
}

func handleStart() {
	yellow.Println("\n==> Starting service...")
	
	mgr, err := getProxyManager()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return
	}

	if !mgr.IsInstalled() {
		yellow.Println("MTProxy is not installed!")
		pressEnterToContinue()
		return
	}

	if err := mgr.Service.Start(); err != nil {
		red.Printf("Failed to start service: %v\n", err)
	} else {
		green.Println("✓ Service started successfully!")
	}

	pressEnterToContinue()
}

func handleStop() {
	yellow.Println("\n==> Stopping service...")
	
	mgr, err := getProxyManager()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return
	}

	if !mgr.IsInstalled() {
		yellow.Println("MTProxy is not installed!")
		pressEnterToContinue()
		return
	}

	if err := mgr.Service.Stop(); err != nil {
		red.Printf("Failed to stop service: %v\n", err)
	} else {
		green.Println("✓ Service stopped successfully!")
	}

	pressEnterToContinue()
}

func handleRestart() {
	yellow.Println("\n==> Restarting service...")
	
	mgr, err := getProxyManager()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return
	}

	if !mgr.IsInstalled() {
		yellow.Println("MTProxy is not installed!")
		pressEnterToContinue()
		return
	}

	if err := mgr.Service.Restart(); err != nil {
		red.Printf("Failed to restart service: %v\n", err)
	} else {
		green.Println("✓ Service restarted successfully!")
	}

	pressEnterToContinue()
}

func handleStatus() {
	yellow.Println("\n==> Checking service status...")
	
	mgr, err := getProxyManager()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return
	}

	if !mgr.IsInstalled() {
		yellow.Println("MTProxy is not installed!")
		pressEnterToContinue()
		return
	}

	status, err := mgr.Service.Status()
	if err != nil {
		red.Printf("Failed to get status: %v\n", err)
	} else {
		fmt.Println(status)
	}

	pressEnterToContinue()
}

func handleUpdate() {
	yellow.Println("\n==> Updating MTProto proxy...")
	
	mgr, err := getProxyManager()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return
	}

	if !mgr.IsInstalled() {
		yellow.Println("MTProxy is not installed!")
		pressEnterToContinue()
		return
	}

	if err := mgr.Update(); err != nil {
		red.Printf("Update failed: %v\n", err)
	}

	pressEnterToContinue()
}

func handleUninstall() {
	yellow.Println("\n==> Uninstalling MTProto proxy...")
	
	// Confirm uninstall
	prompt := promptui.Prompt{
		Label:     "Are you sure you want to uninstall MTProxy? (yes/no)",
		IsConfirm: true,
	}

	_, err := prompt.Run()
	if err != nil {
		fmt.Println("Uninstall cancelled")
		pressEnterToContinue()
		return
	}

	mgr, err := getProxyManager()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return
	}

	if err := mgr.Uninstall(); err != nil {
		red.Printf("Uninstall failed: %v\n", err)
	}

	pressEnterToContinue()
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func pressEnterToContinue() {
	fmt.Print("\nPress Enter to continue...")
	fmt.Scanln()
}

func getProxyManager() (*proxy.Manager, error) {
	return proxy.NewManager()
}

func collectInstallationParams(mgr *proxy.Manager) bool {
	// Check if running as root
	if !utils.IsRoot() {
		red.Println("Error: This installer must be run as root (use sudo)")
		pressEnterToContinue()
		return false
	}

	// Ask for port
	portPrompt := promptui.Prompt{
		Label:   "Proxy Port",
		Default: "443",
		Validate: func(input string) error {
			port, err := strconv.Atoi(input)
			if err != nil || port < 1 || port > 65535 {
				return fmt.Errorf("invalid port number")
			}
			return nil
		},
	}

	portStr, err := portPrompt.Run()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return false
	}
	mgr.Config.Port, _ = strconv.Atoi(portStr)

	// Ask for number of workers
	workerPrompt := promptui.Prompt{
		Label:   "Number of Workers",
		Default: "1",
		Validate: func(input string) error {
			workers, err := strconv.Atoi(input)
			if err != nil || workers < 1 {
				return fmt.Errorf("invalid worker count")
			}
			return nil
		},
	}

	workerStr, err := workerPrompt.Run()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return false
	}
	mgr.Config.Workers, _ = strconv.Atoi(workerStr)

	// Ask about FakeTLS
	fakeTLSPrompt := promptui.Select{
		Label: "Enable FakeTLS obfuscation?",
		Items: []string{"Yes", "No"},
	}

	_, fakeTLSChoice, err := fakeTLSPrompt.Run()
	if err != nil {
		red.Printf("Error: %v\n", err)
		pressEnterToContinue()
		return false
	}

	useFakeTLS := fakeTLSChoice == "Yes"
	mgr.Config.FakeTLSEnabled = useFakeTLS

	// Generate secrets
	inst, err := utils.GenerateSecret(16)
	if err != nil {
		red.Printf("Failed to generate secret: %v\n", err)
		pressEnterToContinue()
		return false
	}

	if useFakeTLS {
		inst = "dd" + inst
	}

	mgr.Config.Secrets = []string{inst}

	return true
}

func collectObfuscationSettings(mgr *proxy.Manager) {
	modePrompt := promptui.Select{
		Label: "Select obfuscation mode",
		Items: []string{"None", "Basic", "Aggressive", "Custom"},
	}

	_, mode, err := modePrompt.Run()
	if err != nil {
		red.Printf("Error: %v\n", err)
		return
	}

	mgr.Config.ObfuscationMode = mode
	mgr.Config.ObfuscationEnabled = mode != "None"

	if err := mgr.Config.Save(mgr.Config.ConfigDir + "/config.yaml"); err != nil {
		red.Printf("Failed to save config: %v\n", err)
	} else {
		green.Println("✓ Obfuscation settings saved successfully!")
		yellow.Println("Note: Restart the service for changes to take effect")
	}
}

func collectDomainSettings(mgr *proxy.Manager) {
	enablePrompt := promptui.Select{
		Label: "Enable domain fronting?",
		Items: []string{"Yes", "No"},
	}

	_, choice, err := enablePrompt.Run()
	if err != nil {
		red.Printf("Error: %v\n", err)
		return
	}

	if choice == "No" {
		mgr.Config.DomainFrontingEnabled = false
		if err := mgr.Config.Save(mgr.Config.ConfigDir + "/config.yaml"); err != nil {
			red.Printf("Failed to save config: %v\n", err)
		} else {
			green.Println("✓ Domain fronting disabled")
		}
		return
	}

	domainPrompt := promptui.Prompt{
		Label: "Enter domain name",
	}

	domain, err := domainPrompt.Run()
	if err != nil {
		red.Printf("Error: %v\n", err)
		return
	}

	mgr.Config.DomainFrontingEnabled = true
	mgr.Config.Domain = domain

	if err := mgr.Config.Save(mgr.Config.ConfigDir + "/config.yaml"); err != nil {
		red.Printf("Failed to save config: %v\n", err)
	} else {
		green.Println("✓ Domain fronting settings saved successfully!")
		yellow.Println("Note: You'll need to configure TLS certificates separately")
	}
}

