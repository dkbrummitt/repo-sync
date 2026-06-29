package prompt

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// OverwriteDecision represents the user's choice for resolving a file conflict.
type OverwriteDecision string

const (
	OverwriteYes OverwriteDecision = "yes"
	OverwriteNo  OverwriteDecision = "no"
	OverwriteAll OverwriteDecision = "all"
)

// Prompter handles prompting on CLI.
type Prompter struct {
	reader *bufio.Reader
	writer io.Writer
}

// NewPrompter creates a Prompter wrapping input and output.
func NewPrompter(in io.Reader, out io.Writer) *Prompter {
	return &Prompter{
		reader: bufio.NewReader(in),
		writer: out,
	}
}

// AskOverwrite asks the user if they want to overwrite a conflicting file.
func (p *Prompter) AskOverwrite(filePath string) (OverwriteDecision, error) {
	for {
		fmt.Fprintf(p.writer, "Conflict: File %q already exists in destination with different content.\nOverwrite? (y)es / (n)o / (a)ll: ", filePath)
		input, err := p.reader.ReadString('\n')
		if err != nil {
			return OverwriteNo, fmt.Errorf("failed to read input: %w", err)
		}

		input = strings.TrimSpace(strings.ToLower(input))
		switch input {
		case "y", "yes":
			return OverwriteYes, nil
		case "n", "no":
			return OverwriteNo, nil
		case "a", "all":
			return OverwriteAll, nil
		default:
			fmt.Fprintln(p.writer, "Invalid input. Please enter 'y', 'n', or 'a'.")
		}
	}
}

// AskDelete asks the user to confirm deletion of an orphaned file or folder in the destination.
func (p *Prompter) AskDelete(path string, isDir bool) (bool, error) {
	label := "file"
	if isDir {
		label = "directory"
	}
	for {
		fmt.Fprintf(p.writer, "Orphaned target: Mapped %s %q is not present in source.\nDelete from destination? (y)es / (n)o: ", label, path)
		input, err := p.reader.ReadString('\n')
		if err != nil {
			return false, fmt.Errorf("failed to read input: %w", err)
		}

		input = strings.TrimSpace(strings.ToLower(input))
		switch input {
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		default:
			fmt.Fprintln(p.writer, "Invalid input. Please enter 'y' or 'n'.")
		}
	}
}
