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
		"Alimentação":            {1, "ff6b22"},
		"Mercado":                {5102, "ff6b22"},
		"Restaurante":            {2, "ff6b22"},
		"Delivery":               {10, "ff6b22"},
		"Padaria e café":         {31, "ff6b22"},
		"Moradia":                {200, "673ab7"},
		"Aluguel":                {950, "673ab7"},
		"Condomínio":             {290, "673ab7"},
		"Manutenção":             {250, "673ab7"},
		"Contas da casa":         {231, "ffcc00"},
		"Luz":                    {231, "ffcc00"},
		"Água":                   {270, "ffcc00"},
		"Gás":                    {271, "ffcc00"},
		"Internet":               {440, "ffcc00"},
		"Celular":                {420, "ffcc00"},
		"Transporte":             {330, "2196f3"},
		"Combustível":            {341, "2196f3"},
		"App de transporte":      {320, "2196f3"},
		"Transporte público":     {310, "2196f3"},
		"Estacionamento":         {300, "2196f3"},
		"Manutenção do veículo":  {251, "2196f3"},
		"Saúde e beleza":         {500, "ff3b30"},
		"Farmácia":               {862, "ff3b30"},
		"Consultas":              {840, "ff3b30"},
		"Academia":               {510, "ff3b30"},
		"Salão e cosméticos":     {190, "ff3b30"},
		"Assinaturas":            {450, "9c27b0"},
		"Streaming":              {550, "9c27b0"},
		"Apps e serviços":        {1022, "9c27b0"},
		"Compras":                {5100, "ff9500"},
		"Roupas":                 {110, "ff9500"},
		"Eletrônicos":            {431, "ff9500"},
		"Eletrodomésticos":       {232, "ff9500"},
		"Móveis e decoração":     {220, "ff9500"},
		"Presentes":              {710, "ff9500"},
		"Lazer":                  {560, "5ac8fa"},
		"Cinema e shows":         {552, "5ac8fa"},
		"Jogos":                  {560, "5ac8fa"},
		"Bares e festas":         {32, "5ac8fa"},
		"Viagens":                {390, "2196f3"},
		"Passagens":              {390, "2196f3"},
		"Hospedagem":             {597, "2196f3"},
		"Passeios":               {590, "2196f3"},
		"Educação":               {640, "673ab7"},
		"Cursos":                 {660, "673ab7"},
		"Livros":                 {611, "673ab7"},
		"Mensalidade":            {640, "673ab7"},
		"Pets":                   {580, "ff6b22"},
		"Ração":                  {589, "ff6b22"},
		"Veterinário":            {840, "ff6b22"},
		"Banho e tosa":           {580, "ff6b22"},
		"Impostos e taxas":       {970, "8e8e93"},
		"IPTU/IPVA":              {950, "8e8e93"},
		"Taxas bancárias":        {900, "8e8e93"},
		"Imposto de renda":       {970, "8e8e93"},
		"Empresa":                {2000, "ff2d55"},
		"DAS (MEI/Simples)":      {290, "ff2d55"},
		"Fornecedores":           {471, "ff2d55"},
		"Ferramentas e sistemas": {1021, "ff2d55"},
		"Imprevistos":            {211, "000000"},
		"Emergências":            {811, "000000"},
		"Outros":                 {211, "000000"},
	},
	incomeType: {
		"Salário":         {2010, "4cd964"},
		"Pró-labore":      {2000, "009688"},
		"Rendimentos":     {2101, "4cd964"},
		"Reembolsos":      {920, "009688"},
		"Outras entradas": {3010, "4cd964"},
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
	wanted := normalize(name)

	for _, styles := range []map[string]style{presets[kind], extras} {
		for presetName, s := range styles {
			if normalize(presetName) == wanted {
				return s, true
			}
		}
	}

	return style{}, false
}

// unstyled reports a category that nobody chose a look for.
func unstyled(s style) bool {
	return s.icon == defaultIcon && (s.color == defaultColor || s.color == seedColor)
}

// Run repairs the categories of one user data database and records the marker, in one transaction.
// It returns how many categories changed; after the first successful run it does nothing.
func Run(ctx context.Context, db *sql.DB, now time.Time) (int, error) {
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
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM finance_data_repair WHERE name = $1", Name).Scan(&done); err != nil {
		return 0, fmt.Errorf("category repair: %w", err)
	}

	if done > 0 {
		return 0, nil
	}

	all, err := load(ctx, tx)
	if err != nil {
		return 0, fmt.Errorf("category repair: %w", err)
	}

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

	if _, err := tx.ExecContext(ctx, "INSERT INTO finance_data_repair (name, applied_unix_time) VALUES ($1, $2)", Name, now.Unix()); err != nil {
		return 0, fmt.Errorf("category repair: %w", err)
	}

	return changed, tx.Commit()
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
