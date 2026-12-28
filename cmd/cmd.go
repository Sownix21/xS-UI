package cmd

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	"github.com/Sownix21/xS-UI/cmd/migration"
	"github.com/Sownix21/xS-UI/config"
	"golang.org/x/term"
)

func ParseCmd() {
	var showVersion bool
	flag.BoolVar(&showVersion, "v", false, "show version")

	adminCmd := flag.NewFlagSet("admin", flag.ExitOnError)
	settingCmd := flag.NewFlagSet("setting", flag.ExitOnError)
	backupCmd := flag.NewFlagSet("backup", flag.ExitOnError)

	var username string
	var password string
	var passwordStdin, interactive bool
	var port int
	var path string
	var subPort int
	var subPath, subDomain, subCertFile, subKeyFile string
	var clearSubCert bool
	var domain string
	var certFile string
	var keyFile string
	var clearCert bool
	var reset bool
	var assumeYes bool
	var show bool
	var output string
	var exclude string
	backupCmd.StringVar(&output, "output", "", "backup output file path (use - for stdout)")
	backupCmd.StringVar(&exclude, "exclude", "", "comma-separated tables to exclude: changes,stats")
	settingCmd.BoolVar(&reset, "reset", false, "reset panel and subscription settings, preserving sing-box, DNS and routing")
	settingCmd.BoolVar(&show, "show", false, "show current settings")
	settingCmd.IntVar(&port, "port", 0, "set panel port")
	settingCmd.StringVar(&path, "path", "", "set panel path")
	settingCmd.StringVar(&domain, "domain", "", "set panel domain")
	settingCmd.StringVar(&certFile, "certFile", "", "set panel cert file path")
	settingCmd.StringVar(&keyFile, "keyFile", "", "set panel key file path")
	settingCmd.BoolVar(&clearCert, "clearCert", false, "clear the panel cert and key paths, to serve HTTP")
	settingCmd.IntVar(&subPort, "subPort", 0, "set sub port")
	settingCmd.StringVar(&subDomain, "subDomain", "", "set subscription domain")
	settingCmd.StringVar(&subCertFile, "subCertFile", "", "set subscription certificate path")
	settingCmd.StringVar(&subKeyFile, "subKeyFile", "", "set subscription private key path")
	settingCmd.BoolVar(&clearSubCert, "clearSubCert", false, "clear the subscription certificate and key")
	settingCmd.StringVar(&subPath, "subPath", "", "set sub path")

	adminCmd.BoolVar(&show, "show", false, "show first admin credentials")
	adminCmd.BoolVar(&reset, "reset", false, "reset first admin credentials")
	adminCmd.BoolVar(&assumeYes, "yes", false, "skip the confirmation prompt for -reset")
	adminCmd.StringVar(&username, "username", "", "set login username")
	adminCmd.BoolVar(&interactive, "interactive", false, "prompt for username and password")
	adminCmd.BoolVar(&passwordStdin, "password-stdin", false, "read the login password from one line of standard input")
	adminCmd.StringVar(&password, "password", "", "set login password")

	oldUsage := flag.Usage
	flag.Usage = func() {
		oldUsage()
		fmt.Println()
		fmt.Println("Commands:")
		fmt.Println("    admin          set/reset/show first admin credentials")
		fmt.Println("    uri            Show panel URI")
		fmt.Println("    migrate        migrate form older version")
		fmt.Println("    setting        set/reset/show settings")
		fmt.Println("    healthcheck    exit 0 if the panel is listening on its configured port")
		fmt.Println("    backup         create a database backup")
		fmt.Println()
		adminCmd.Usage()
		fmt.Println()
		settingCmd.Usage()
		fmt.Println()
		backupCmd.Usage()
	}

	flag.Parse()
	if showVersion {
		fmt.Println("xS-UI Panel\t", config.GetVersion())
		info, ok := debug.ReadBuildInfo()
		if ok {
			for _, dep := range info.Deps {
				if dep.Path == "github.com/sagernet/sing-box" {
					fmt.Println("Sing-Box\t", dep.Version)
					break
				}
			}
		}
		return
	}

	switch os.Args[1] {
	case "admin":
		err := adminCmd.Parse(os.Args[2:])
		if err != nil {
			fmt.Println(err)
			return
		}
		switch {
		case show:
			showAdmin()
		case reset:
			resetAdmin(assumeYes)
		default:
			if interactive {
				if passwordStdin || password != "" || username != "" {
					fmt.Fprintln(os.Stderr, "interactive mode accepts no credentials as arguments")
					os.Exit(1)
				}
				fmt.Print("Admin username [admin]: ")
				line, err := bufio.NewReader(os.Stdin).ReadString('\n')
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				username = strings.TrimSpace(line)
				if username == "" {
					username = "admin"
				}
				fmt.Print("Admin password: ")
				secret, err := term.ReadPassword(int(os.Stdin.Fd()))
				fmt.Println()
				if err != nil || len(secret) == 0 {
					fmt.Fprintln(os.Stderr, "could not read a non-empty password")
					os.Exit(1)
				}
				password = string(secret)
			}
			if passwordStdin {
				scanner := bufio.NewScanner(os.Stdin)
				if password != "" || !scanner.Scan() || scanner.Text() == "" {
					fmt.Fprintln(os.Stderr, "expected a non-empty password on stdin only")
					os.Exit(1)
				}
				password = scanner.Text()
			}
			if err := updateAdmin(username, password); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			showAdmin()
		}

	case "uri":
		getPanelURI()

	case "healthcheck":
		healthCheck()

	case "migrate":
		if err := migration.MigrateDb(); err != nil {
			fmt.Println("Migration failed:", err)
			os.Exit(1)
		}

	case "setting":
		err := settingCmd.Parse(os.Args[2:])
		if err != nil {
			fmt.Println(err)
			return
		}
		switch {
		case show:
			showSetting()
		case reset:
			resetSetting()
		default:
			updateSetting(port, path, domain, certFile, keyFile, clearCert, subPort, subPath, subDomain, subCertFile, subKeyFile, clearSubCert)
			showSetting()
		}

	case "backup":
		err := backupCmd.Parse(os.Args[2:])
		if err != nil {
			fmt.Println(err)
			return
		}
		backupDb(output, exclude)
	default:
		fmt.Println("Invalid subcommands")
		flag.Usage()
	}
}
