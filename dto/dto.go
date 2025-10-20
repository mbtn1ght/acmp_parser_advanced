package dto

// DTO для строки таблицы ACMP
type GetData struct {
	ID       string `json:"id"`
	Date     string `json:"date"`
	Author   string `json:"author"`
	Task     string `json:"task"`
	Language string `json:"language"`
	Result   string `json:"result"`
	Test     string `json:"test"`
	Time     string `json:"time"`
	Memory   string `json:"memory"`
}
