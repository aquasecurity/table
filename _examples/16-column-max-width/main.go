package main

import (
	"os"

	"github.com/aquasecurity/table"
)

func main() {

	t := table.New(os.Stdout)

	t.SetAvailableWidth(80)
	t.SetColumnMaxWidth(20)
	t.SetHeaders("ID", "Name", "Notes")
	t.AddRow("1", "Alice", "This is a long note that will wrap at twenty characters.")
	t.AddRow("2", "Bob", "Short note")
	t.AddRow("3", "Charlie", "Another long note that demonstrates how text wraps inside a cell")

	t.Render()
}
