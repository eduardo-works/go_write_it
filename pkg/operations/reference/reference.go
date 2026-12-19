package reference

import "github.com/eduardo-works/go_writeit/pkg/terminal"

// Process prints the WriteIt formatting reference.
func Process() {
	terminal.Blank()
	terminal.Line("{Bold}{BlueSoft}WritΞIt — Formatting reference")

	printMaster()
	printPart()
	printManuscript()

	terminal.Blank()
}

// printMaster prints the master formatting reference.
func printMaster() {
	printSection("MASTER")

	printFormatting(
		"# Title",
		"Project title.",
	)

	terminal.Separator()

	printFormatting(
		"::: {custom-style=\"WT_AUTHOR_INFO\"}\nAuthor information\n:::",
		"Author information and statistics.",
	)
}

// printPart prints the part formatting reference.
func printPart() {
	printSection("PART")

	printFormatting(
		"# Part title",
		"Part heading.",
	)

	terminal.Separator()

	printFormatting(
		"::: {custom-style=\"PART_NAME\"}\nPart name\n:::",
		"Optional part name.",
	)

	terminal.Separator()

	printFormatting(
		"::: {custom-style=\"PART_EPIGRAPH\"}\nEpigraph\n:::",
		"Part epigraph.",
	)

	terminal.Separator()

	printFormatting(
		"::: {custom-style=\"PART_EPIGRAPH_AUTHOR\"}\nAuthor\n:::",
		"Epigraph author.",
	)
}

// printManuscript prints the manuscript formatting reference.
func printManuscript() {
	printSection("MANUSCRIPT")

	printFormatting(
		"# Chapter title",
		"Main manuscript heading.",
	)

	terminal.Separator()

	printFormatting(
		"***",
		"Scene divider.",
	)

	terminal.Separator()

	printFormatting(
		"%%%Poem",
		"Poetry block. Ends with an empty line.",
	)

	terminal.Separator()

	printFormatting(
		"%%%PoemEven",
		"Alternative poetry block. Ends with an empty line.",
	)

	terminal.Separator()

	printFormatting(
		"%%%TheEnd",
		"End of manuscript marker.",
	)
}

// printSection prints a section heading.
func printSection(title string) {
	terminal.Blank()
	terminal.Line("{Bold}{YellowSoft}%s", title)
	terminal.Blank()
}

// printFormatting prints a formatting identifier and its description.
func printFormatting(identifier, description string) {
	terminal.Line("{GreenSoft}%s", identifier)
	terminal.Line("{Gray}%s", description)
}
