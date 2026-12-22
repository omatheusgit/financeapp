// Package categoryrepair fixes, once, the categories that the quick create of PR 253 saved with the
// base defaults (icon 1, the food icon, and color black) instead of an icon of their own.
package categoryrepair

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Name is the marker stored in finance_data_repair.
const Name = "category-food-icon-2026-12"

const (
	defaultIcon  = 1
	defaultColor = "000000"
	seedColor    = "607d8b" // color the first test data load gave to every category
	incomeType   = 1
	expenseType  = 2
)

type style struct {
	icon  int64
	color string
}

var fallback = style{561, "8e8e93"}

// Same names, icons and colors as src/consts/finance_category.ts.
var presets = map[int]map[string]style{
	expenseType: {
		"Alimentação":            {1, "0b7a8f"},
		"Mercado":                {5102, "0b7a8f"},
		"Restaurante":            {2, "0b7a8f"},
		"Delivery":               {10, "0b7a8f"},
		"Padaria e café":         {31, "0b7a8f"},
		"Moradia":                {200, "3d5a6c"},
		"Aluguel":                {950, "3d5a6c"},
		"Condomínio":             {290, "3d5a6c"},
		"Manutenção":             {250, "3d5a6c"},
		"Contas da casa":         {231, "f2b134"},
		"Luz":                    {231, "f2b134"},
		"Água":                   {270, "f2b134"},
		"Gás":                    {271, "f2b134"},
		"Internet":               {440, "f2b134"},
		"Celular":                {420, "f2b134"},
		"Transporte":             {330, "0b7a8f"},
		"Combustível":            {341, "0b7a8f"},
		"App de transporte":      {320, "0b7a8f"},
		"Transporte público":     {310, "0b7a8f"},
		"Estacionamento":         {300, "0b7a8f"},
		"Manutenção do veículo":  {251, "0b7a8f"},
		"Saúde e beleza":         {500, "3d5a6c"},
		"Farmácia":               {862, "3d5a6c"},
		"Consultas":              {840, "3d5a6c"},
		"Academia":               {510, "3d5a6c"},
		"Salão e cosméticos":     {190, "3d5a6c"},
		"Assinaturas":            {450, "0b7a8f"},
		"Streaming":              {550, "0b7a8f"},
		"Apps e serviços":        {1022, "0b7a8f"},
		"Compras":                {5100, "f2b134"},
		"Roupas":                 {110, "f2b134"},
		"Eletrônicos":            {431, "f2b134"},
		"Eletrodomésticos":       {232, "f2b134"},
		"Móveis e decoração":     {220, "f2b134"},
		"Presentes":              {710, "f2b134"},
		"Lazer":                  {560, "0b7a8f"},
		"Cinema e shows":         {552, "0b7a8f"},
		"Jogos":                  {560, "0b7a8f"},
		"Bares e festas":         {32, "0b7a8f"},
		"Viagens":                {390, "0b7a8f"},
		"Passagens":              {390, "0b7a8f"},
		"Hospedagem":             {597, "0b7a8f"},
		"Passeios":               {590, "0b7a8f"},
		"Educação":               {640, "3d5a6c"},
		"Cursos":                 {660, "3d5a6c"},
		"Livros":                 {611, "3d5a6c"},
		"Mensalidade":            {640, "3d5a6c"},
		"Pets":                   {580, "f2b134"},
		"Ração":                  {589, "f2b134"},
		"Veterinário":            {840, "f2b134"},
		"Banho e tosa":           {580, "f2b134"},
		"Impostos e taxas":       {970, "3d5a6c"},
		"IPTU/IPVA":              {950, "3d5a6c"},
		"Taxas bancárias":        {900, "3d5a6c"},
		"Imposto de renda":       {970, "3d5a6c"},
		"Empresa":                {2000, "0b7a8f"},
		"DAS (MEI/Simples)":      {290, "0b7a8f"},
		"Fornecedores":           {471, "0b7a8f"},
		"Ferramentas e sistemas": {1021, "0b7a8f"},
		"Imprevistos":            {211, "3d5a6c"},
		"Emergências":            {811, "3d5a6c"},
		"Outros":                 {211, "3d5a6c"},
	},
	incomeType: {
		"Salário":         {2010, "0b7a8f"},
		"Pró-labore":      {2000, "3d5a6c"},
		"Rendimentos":     {2101, "0b7a8f"},
		"Reembolsos":      {920, "3d5a6c"},
		"Outras entradas": {3010, "f2b134"},
	},
}

// Names that are not in the presets: the categories of the first test data load (scripts/seed).
var extras = map[string]style{
	"Padaria":             {13, "e67e22"},
	"Aplicativo":          {320, "1e88e5"},
	"Saúde":               {500, "e53935"},
	"Música":              {553, "8e24aa"},
	"Nuvem":               {90600, "8e24aa"},
	"Casa":                {220, "d81b60"},
	"Beleza":              {190, "f06292"},
	"Cabelo":              {190, "f06292"},
	"Cinema":              {550, "43a047"},
	"Tarifas":             {920, "546e7a"},
	"IPVA":                {330, "546e7a"},
	"DAS":                 {950, "455a64"},
	"Ferramentas":         {250, "455a64"},
	"Receita da empresa":  {2000, "388e3c"},
	"Serviços":            {1021, "388e3c"},
	"Reserva":             {981, "00796b"},
	"Transferências":      {4000, "607d8b"},
	"Pagamento de fatura": {980, "607d8b"},
	"Aporte":              {981, "607d8b"},
}

type category struct {
	id       int64
	parentID int64
	kind     int
	name     string
	style    style
}

func normalize(name string) string {
	result, _, err := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), name)
	if err != nil {
		result = name
	}

	return strings.ToLower(strings.TrimSpace(result))
}

func presetStyle(kind int, name string) (style, bool) {
	for _, styles := range []map[string]style{presets[kind], extras} {
		if s, ok := lookup(styles, name); ok {
			return s, true
		}
	}

	return style{}, false
}

// unstyled reports a category that nobody chose a look for.
func unstyled(s style) bool {
	return s.icon == defaultIcon && (s.color == defaultColor || s.color == seedColor)
}

// lookup finds a style by name, ignoring case and accents.
func lookup(styles map[string]style, name string) (style, bool) {
	wanted := normalize(name)

	for presetName, s := range styles {
		if normalize(presetName) == wanted {
			return s, true
		}
	}

	return style{}, false
}

// once runs a repair on one user data database and records its marker, in one transaction.
// After the first successful run it does nothing.
func once(ctx context.Context, db *sql.DB, marker string, now time.Time, repair func(*sql.Tx, map[int64]*category) (int, error)) (int, error) {
	// The finance migrations also run on databases without the base tables (module tests).
	probe, err := db.QueryContext(ctx, "SELECT category_id FROM transaction_category LIMIT 1")
	if err != nil {
		return 0, nil
	}
	if err := probe.Close(); err != nil {
		return 0, err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var done int
	// $1 works on PostgreSQL and SQLite.
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM finance_data_repair WHERE name = $1", marker).Scan(&done); err != nil {
		return 0, fmt.Errorf("category repair: %w", err)
	}

	if done > 0 {
		return 0, nil
	}

	all, err := load(ctx, tx)
	if err != nil {
		return 0, fmt.Errorf("category repair: %w", err)
	}

	changed, err := repair(tx, all)
	if err != nil {
		return 0, err
	}

	if _, err := tx.ExecContext(ctx, "INSERT INTO finance_data_repair (name, applied_unix_time) VALUES ($1, $2)", marker, now.Unix()); err != nil {
		return 0, fmt.Errorf("category repair: %w", err)
	}

	return changed, tx.Commit()
}

// Run gives an icon and a color to the categories nobody chose a look for.
// It returns how many categories changed; after the first successful run it does nothing.
func Run(ctx context.Context, db *sql.DB, now time.Time) (int, error) {
	return once(ctx, db, Name, now, func(tx *sql.Tx, all map[int64]*category) (int, error) {
		changed := 0

		// Primaries first, so a subcategory can inherit the repaired style of its parent.
		for _, primaries := range []bool{true, false} {
			for _, c := range all {
				if (c.parentID == 0) != primaries || !unstyled(c.style) {
					continue
				}

				next, ok := presetStyle(c.kind, c.name)

				if !ok {
					next = fallback

					if parent, found := all[c.parentID]; found && !unstyled(parent.style) {
						next = parent.style
					}
				}

				c.style = next

				if _, err := tx.ExecContext(ctx, "UPDATE transaction_category SET icon = $1, color = $2, updated_unix_time = $3 WHERE category_id = $4", next.icon, next.color, now.Unix(), c.id); err != nil {
					return 0, fmt.Errorf("category repair: %w", err)
				}

				changed++
			}
		}

		return changed, nil
	})
}

// load returns every live category with a system icon, by id.
func load(ctx context.Context, tx *sql.Tx) (map[int64]*category, error) {
	rows, err := tx.QueryContext(ctx, "SELECT category_id, parent_category_id, type, name, icon, color FROM transaction_category WHERE deleted = $1 AND (icon_type IS NULL OR icon_type = 0)", false)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	all := map[int64]*category{}

	for rows.Next() {
		c := &category{}

		if err := rows.Scan(&c.id, &c.parentID, &c.kind, &c.name, &c.style.icon, &c.style.color); err != nil {
			return nil, err
		}

		all[c.id] = c
	}

	return all, rows.Err()
}
