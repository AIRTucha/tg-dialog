package bot

// ButtonLayout defines keyboard layout as rows of button labels.
type ButtonLayout [][]string

// NewSingleRowLayout creates a layout with all buttons in a single row.
func NewSingleRowLayout(buttons ...string) ButtonLayout {
	return ButtonLayout{buttons}
}

// NewGridLayout arranges buttons into rows with the given column count.
// Buttons are filled left-to-right, top-to-bottom.
func NewGridLayout(cols int, buttons ...string) ButtonLayout {
	if cols <= 0 {
		return ButtonLayout{buttons}
	}
	var layout ButtonLayout
	for i := 0; i < len(buttons); i += cols {
		end := i + cols
		if end > len(buttons) {
			end = len(buttons)
		}
		layout = append(layout, buttons[i:end])
	}
	return layout
}
