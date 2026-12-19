package finance

type DefaultCategory struct {
	Name  string
	Kind  string
	Color string
	Icon  string
}

// DefaultCategories são semeadas na criação da casa (e backfill na migração 00002).
var DefaultCategories = []DefaultCategory{
	{Name: "Salário", Kind: "income", Color: "#16a34a", Icon: "wallet"},
	{Name: "Outros ganhos", Kind: "income", Color: "#22c55e", Icon: "plus-circle"},
	{Name: "Moradia", Kind: "expense", Color: "#ef4444", Icon: "home"},
	{Name: "Mercado", Kind: "expense", Color: "#f97316", Icon: "shopping-cart"},
	{Name: "Transporte", Kind: "expense", Color: "#eab308", Icon: "car"},
	{Name: "Saúde", Kind: "expense", Color: "#ec4899", Icon: "heart-pulse"},
	{Name: "Educação", Kind: "expense", Color: "#3b82f6", Icon: "book-open"},
	{Name: "Lazer", Kind: "expense", Color: "#8b5cf6", Icon: "gamepad-2"},
	{Name: "Assinaturas", Kind: "expense", Color: "#06b6d4", Icon: "repeat"},
	{Name: "Dívidas", Kind: "expense", Color: "#dc2626", Icon: "landmark"},
	{Name: "Outros", Kind: "expense", Color: "#64748b", Icon: "circle"},
}
