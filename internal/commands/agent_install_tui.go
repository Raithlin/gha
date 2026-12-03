package commands

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func agentInstallTerminal(stream any) bool {
	file, ok := stream.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}

func runInteractiveAgentInstall(cmd *cobra.Command, input io.Reader, detected []agentInstallation) error {
	output := cmd.OutOrStdout()
	options, err := printAgentInstallOptions(output, detected)
	if err != nil {
		return err
	}
	reader := bufio.NewReader(input)
	selection, err := readAgentInstallAnswer(reader)
	if err != nil {
		return err
	}
	if selection == "" {
		return cancelAgentInstall(output)
	}
	targets, err := numberedAgentInstallTargets(options, selection)
	if err != nil {
		return err
	}
	if err := installAgentTargets(cmd, targets, true); err != nil {
		return err
	}
	if _, err := fmt.Fprint(output, "Apply these changes? [y/N]: "); err != nil {
		return err
	}
	answer, err := readAgentInstallAnswer(reader)
	if err != nil {
		return err
	}
	if !strings.EqualFold(answer, "y") && !strings.EqualFold(answer, "yes") {
		return cancelAgentInstall(output)
	}
	return installAgentTargets(cmd, targets, false)
}

func printAgentInstallOptions(output io.Writer, detected []agentInstallation) ([]agentInstallation, error) {
	detectedIDs := make(map[string]bool, len(detected))
	for _, target := range detected {
		detectedIDs[target.ID] = true
	}
	if _, err := fmt.Fprintln(output, "Select coding agents for GHA setup"); err != nil {
		return nil, err
	}
	var options []agentInstallation
	for index, id := range supportedAgentIDs() {
		target, err := agentInstallationFor(id)
		if err != nil {
			return nil, err
		}
		status := "supported"
		if detectedIDs[id] {
			status = "detected"
		}
		if _, err := fmt.Fprintf(output, "  %d) %s (%s)\n", index+1, target.Name, status); err != nil {
			return nil, err
		}
		options = append(options, target)
	}
	_, err := fmt.Fprint(output, "Enter one or more numbers separated by commas, or press Enter to cancel: ")
	return options, err
}

func numberedAgentInstallTargets(options []agentInstallation, selection string) ([]agentInstallation, error) {
	var targets []agentInstallation
	selected := make(map[int]bool)
	for _, entry := range strings.Split(selection, ",") {
		number, err := strconv.Atoi(strings.TrimSpace(entry))
		if err != nil || number < 1 || number > len(options) {
			return nil, fmt.Errorf("invalid harness number %q; choose numbers from 1 to %d", entry, len(options))
		}
		if !selected[number] {
			selected[number] = true
			targets = append(targets, options[number-1])
		}
	}
	return targets, nil
}

func readAgentInstallAnswer(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if errors.Is(err, io.EOF) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read installer input: %w", err)
	}
	return strings.TrimSpace(line), nil
}

func cancelAgentInstall(output io.Writer) error {
	_, err := fmt.Fprintln(output, "Installation canceled.")
	return err
}
