package main

import (
	"fmt"
	"os"

	"github.com/Sn0wo2/caelum"
	"github.com/spf13/cobra"
	"golang.org/x/sys/windows/registry"
)

func main() {
	const (
		path     = `Software\Microsoft\InputMethod\Settings\CHS`
		learning = "Enable self-learning"
		cloud    = "Enable Cloud Candidate"
	)

	writer := caelum.DefaultWriter()
	writer.Target = caelum.WriterTargetStdout

	logger, err := caelum.New(caelum.Config{Writers: []caelum.Writer{writer}})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	root := &cobra.Command{
		Use:           "ime-privacy",
		Short:         "Change Microsoft Pinyin learning and cloud suggestion settings",
		Long:          "Change Microsoft Pinyin settings for the current Windows user without administrator rights.\nEnable turns on both self-learning and Bing cloud suggestions. Disable turns both off.\nRequires existing, undocumented registry settings. Status reports stored values, not whether the IME has loaded them.\nDoes not clear dictionaries, change other Windows privacy settings, or guarantee that Windows writes no input data to disk.",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.NoArgs,
		RunE:          func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}

	root.CompletionOptions.DisableDefaultCmd = true
	for _, action := range []struct {
		name, short string
		write       bool
		value       uint32
	}{
		{name: "enable", short: "Turn on self-learning and Bing cloud suggestions", write: true, value: 1},
		{name: "disable", short: "Turn off self-learning and Bing cloud suggestions", write: true},
		{name: "status", short: "Show the stored self-learning and Bing cloud suggestion settings"},
	} {
		root.AddCommand(&cobra.Command{
			Use:   action.name,
			Short: action.short,
			Args:  cobra.NoArgs,
			RunE: func(_ *cobra.Command, _ []string) error {
				access := uint32(registry.QUERY_VALUE)
				if action.write {
					access |= registry.SET_VALUE
				}

				key, err := registry.OpenKey(registry.CURRENT_USER, path, access)
				if err != nil {
					return fmt.Errorf("open Microsoft Pinyin settings at HKCU\\%s: %w", path, err)
				}
				defer func() { _ = key.Close() }()

				settings := [...]struct {
					name, label string
					current     uint64
				}{
					{name: learning, label: "Self-learning"},
					{name: cloud, label: "Bing cloud suggestions"},
				}
				for i := range settings {
					setting := &settings[i]

					current, kind, err := key.GetIntegerValue(setting.name)
					if err != nil {
						return fmt.Errorf("read Microsoft Pinyin setting %q: %w", setting.name, err)
					}

					if kind != registry.DWORD || current > 1 {
						return fmt.Errorf("unsupported Microsoft Pinyin setting %q (registry type %d, value %d)", setting.name, kind, current)
					}

					setting.current = current
				}

				for i := range settings {
					setting := &settings[i]

					if action.write && setting.current != uint64(action.value) {
						if err := key.SetDWordValue(setting.name, action.value); err != nil {
							return fmt.Errorf("write Microsoft Pinyin setting %q: %w", setting.name, err)
						}

						current, kind, err := key.GetIntegerValue(setting.name)
						if err != nil {
							return fmt.Errorf("verify Microsoft Pinyin setting %q after writing: %w", setting.name, err)
						}

						if kind != registry.DWORD || current != uint64(action.value) {
							return fmt.Errorf("setting %q does not match the requested value after writing", setting.name)
						}

						setting.current = current
					}
				}

				for _, setting := range settings {
					state := "on"
					if setting.current == 0 {
						state = "off"
					}

					if err := logger.Info(setting.label + ": " + state); err != nil {
						return err
					}
				}

				if action.write {
					return logger.Info("If the change does not take effect, sign out of Windows and sign back in.")
				}

				return nil
			},
		})
	}

	err = root.Execute()
	if err != nil {
		if logErr := logger.Error(err.Error()); logErr != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}

	if closeErr := logger.Close(); closeErr != nil {
		fmt.Fprintln(os.Stderr, closeErr)
		os.Exit(1)
	}

	if err != nil {
		os.Exit(1)
	}
}
