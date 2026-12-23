//go:build alela

package routes

var paths = map[string]string{
	"plus":   "M12 5v14M5 12h14",
	"search": "M17 17l5 5M19 10.5a8.5 8.5 0 1 1-17 0 8.5 8.5 0 0 1 17 0",
	"all":    "M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z",
	"date":   "M5 5h14q2 0 2 2v12q0 2-2 2H5q-2 0-2-2V7q0-2 2-2M3 10h18M8 3v4m8-4v4",
	"board":  "M3 4h18v16H3zM9 4v16m6-16v16",
	"list":   "M8 5h13M8 12h13M8 19h13M3 5h.5M3 12h.5M3 19h.5",
	"filter": "M3 7h4m4 0h10M3 17h10m4 0h4M7 5h4v4H7zM13 15h4v4h-4z",
	"check":  "M5 12l5 5L20 6",
	"close":  "M6 6l12 12M6 18L18 6",
	"folder": "M3 6q0-2 2-2h5l2 3h7q2 0 2 2v9q0 2-2 2H5q-2 0-2-2z",
	"flag":   "M5 21V4q4-3 8 0t8 0v10q-4 3-8 0t-8 0",
	"menu":   "M3 6h18M3 12h18M3 18h18",
	"done":   "M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0M8 12l3 3 5-6",
	"arrow":  "M9 6l6 6-6 6",
	"trash":  "M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7m4-7v7",
	"note":   "M4 5h16M4 10h16M4 15h12M4 20h8",
}
