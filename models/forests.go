package models

type Forest struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	WidthArea float64 `json:"width_area"`
	Quantity  int     `json:"quantity"`
	District  string  `json:"district"`
	City      string  `json:"city"`
	Province  string  `json:"province"`
	Country   string  `json:"country"`
	Status    string  `json:"status"`
}

type HoursReportForest struct {
	ID           int     `json:"id"`
	ForestID     int     `json:"forest_id"`
	CreditCarbon float64 `json:"credit_carbon"`
	Date         string  `json:"date"`
	Time         string  `json:"time"`
	Status       string  `json:"status"`
	Emergency    bool    `json:"emergency"`
	Temperature  float64 `json:"temperature"`
}
