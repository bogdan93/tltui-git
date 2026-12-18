package calendar

import (
	"fmt"
	"strings"
	"time"
	"tltui/src/render"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	nationalHolidayProjectName = "Arnia"
	nationalHolidayDetailsName = "National Day"
	nationalHolidayHours       = 8.0
)

type NationalHolidayItem struct {
	Date time.Time
	Name string
	Skip bool // day already has workhours
}

type NationalHolidaysModal struct {
	Month time.Month
	Year  int
	Items []NationalHolidayItem
}

type NationalHolidaysConfirmedMsg struct {
	Dates []time.Time
}

type NationalHolidaysCanceledMsg struct{}

func NewNationalHolidaysModal(year int, month time.Month, items []NationalHolidayItem) *NationalHolidaysModal {
	return &NationalHolidaysModal{Month: month, Year: year, Items: items}
}

// datesToFill returns the dates of holidays that are not skipped.
func (m *NationalHolidaysModal) datesToFill() []time.Time {
	var dates []time.Time
	for _, item := range m.Items {
		if !item.Skip {
			dates = append(dates, item.Date)
		}
	}
	return dates
}

func (m *NationalHolidaysModal) Update(msg tea.Msg) (NationalHolidaysModal, tea.Cmd) {
	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "y", "Y", "enter":
			dates := m.datesToFill()
			if len(dates) == 0 {
				return *m, dispatchNationalHolidaysCanceledMsg()
			}
			return *m, dispatchNationalHolidaysConfirmedMsg(dates)

		case "n", "N", "esc":
			return *m, dispatchNationalHolidaysCanceledMsg()
		}
	}
	return *m, nil
}

func (m *NationalHolidaysModal) View(Width, Height int) string {
	var sb strings.Builder

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("39")).
		MarginBottom(1)

	labelStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("241"))

	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("255"))

	skippedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

	infoStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("114")).
		Bold(true)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Italic(true)

	sb.WriteString(titleStyle.Render(fmt.Sprintf("🇷🇴 National Holidays: %s %d", m.Month, m.Year)))
	sb.WriteString("\n\n")

	if len(m.Items) == 0 {
		sb.WriteString(valueStyle.Render("No public holidays this month."))
		sb.WriteString("\n\n")
		sb.WriteString(helpStyle.Render("Enter/ESC: close"))
		return render.RenderSimpleModal(Width, Height, sb.String())
	}

	for _, item := range m.Items {
		dateStr := item.Date.Format("Mon 2006-01-02")
		if item.Skip {
			sb.WriteString(skippedStyle.Render(fmt.Sprintf("%s  %s  (has entries, skipping)", dateStr, item.Name)))
		} else {
			sb.WriteString(labelStyle.Render(dateStr))
			sb.WriteString("  ")
			sb.WriteString(valueStyle.Render(item.Name))
		}
		sb.WriteString("\n")
	}
	sb.WriteString("\n")

	toFill := len(m.datesToFill())
	if toFill == 0 {
		sb.WriteString(valueStyle.Render("All holidays this month already have entries."))
		sb.WriteString("\n\n")
		sb.WriteString(helpStyle.Render("Enter/ESC: close"))
		return render.RenderSimpleModal(Width, Height, sb.String())
	}

	sb.WriteString(infoStyle.Render(fmt.Sprintf(
		"%d day(s) will be filled with %gh %s / %s",
		toFill, nationalHolidayHours, nationalHolidayProjectName, nationalHolidayDetailsName,
	)))
	sb.WriteString("\n\n")
	sb.WriteString(helpStyle.Render("Y/Enter: fill • N/ESC: cancel"))

	return render.RenderSimpleModal(Width, Height, sb.String())
}

func dispatchNationalHolidaysConfirmedMsg(dates []time.Time) tea.Cmd {
	return func() tea.Msg {
		return NationalHolidaysConfirmedMsg{Dates: dates}
	}
}

func dispatchNationalHolidaysCanceledMsg() tea.Cmd {
	return func() tea.Msg {
		return NationalHolidaysCanceledMsg{}
	}
}
