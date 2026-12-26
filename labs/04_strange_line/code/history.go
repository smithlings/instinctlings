package main

// commit is one entry of the invented history. files holds the new content of
// each file it changes. An empty content deletes the file.
type commit struct {
	date, author, message string
	files                 map[string]string
}

const (
	lena  = "Lena <lena@garden.example>"
	tomas = "Tomas <tomas@garden.example>"
	femi  = "Femi <femi@garden.example>"
)

const products = `Watering can;12.996
Bird house;24.500
Garden gloves;7.899
Flower pot;3.250
`

const oldName, newName = "prices.ini", "config/export.conf"

var history = []commit{
	{"2021-03-02T10:12:00+01:00", lena, "Add the nightly price list for the shops", map[string]string{
		"products.csv": products,
		oldName: `# Price list for the shops, made every night
start_at = 02:10
shops = 1-9
send_to = warehouse.garden.example
`,
	}},
	{"2021-03-09T17:48:00+01:00", lena, "fix", map[string]string{
		oldName: `# Price list for the shops, made every night
start_at = 02:10
shops = 1-9
send_to = warehouse.garden.example
round_prices = down
`,
	}},
	{"2021-04-12T09:30:00+02:00", tomas, `Wait 40 minutes before sending

The server in the warehouse restarts at 02:15 and is not ready before
02:45. Lists that arrived in between were empty. Shop 3 opened without
prices twice last week.
`, map[string]string{
		oldName: `# Price list for the shops, made every night
start_at = 02:10
wait_minutes = 40
shops = 1-9
send_to = warehouse.garden.example
round_prices = down
`,
	}},
	{"2021-06-01T11:05:00+02:00", lena, "Write down which shop has which till", map[string]string{
		"docs/tills.md": `# Tills

- Shops 1 to 9: old software
`,
	}},
	{"2021-09-20T14:21:00+02:00", tomas, `Put "sep=;" in front of the list

The old till software drops the first line of a file and says nothing.
The watering can never had a price in the shops. Now it drops this line
instead. The new software knows "sep=;" and leaves it out by itself.
`, map[string]string{
		oldName: `# Price list for the shops, made every night
start_at = 02:10
wait_minutes = 40
shops = 1-9
send_to = warehouse.garden.example
first_line = sep=;
round_prices = down
`,
	}},
	{"2022-02-14T16:00:00+01:00", lena, "Move the settings to config/", map[string]string{
		oldName: "",
		newName: `# Price list for the shops, made every night
start_at = 02:10
wait_minutes = 40
shops = 1-9
send_to = warehouse.garden.example
first_line = sep=;
round_prices = down
`,
	}},
	{"2022-05-30T08:45:00+02:00", lena, `Open shops 10 to 16

This is my last change here. Please ask Tomas from June on.
`, map[string]string{
		newName: `# Price list for the shops, made every night
start_at = 02:10
wait_minutes = 40
shops = 1-16
send_to = warehouse.garden.example
first_line = sep=;
round_prices = down
`,
		"docs/tills.md": `# Tills

- Shops 1 to 9: old software
- Shops 10 to 16: new software
`,
	}},
	{"2023-05-08T10:33:00+02:00", tomas, `Send the list to the new file server

The one in the warehouse was switched off on Friday. The new one runs
day and night. Only the address changes.
`, map[string]string{
		newName: `# Price list for the shops, made every night
start_at = 02:10
wait_minutes = 40
shops = 1-16
send_to = files.garden.example
first_line = sep=;
round_prices = down
`,
	}},
	{"2024-01-22T13:10:00+01:00", tomas, "New tills in shops 1 to 6", map[string]string{
		"docs/tills.md": `# Tills

- Shops 1 to 6: new software
- Shops 7 to 9: old software
- Shops 10 to 16: new software
`,
	}},
	{"2025-03-17T09:02:00+01:00", femi, "Align the settings", map[string]string{
		newName: `# Price list for the shops, made every night
start_at     = 02:10
wait_minutes = 40
shops        = 1-16
send_to      = files.garden.example
first_line   = sep=;
round_prices = down
`,
	}},
	{"2026-02-03T15:26:00+01:00", tomas, `New tills in shops 7 and 8

Shop 9 keeps the old one until it moves to the new building.
`, map[string]string{
		"docs/tills.md": `# Tills

- Shops 1 to 8: new software
- Shop 9: old software
- Shops 10 to 16: new software
`,
	}},
}
