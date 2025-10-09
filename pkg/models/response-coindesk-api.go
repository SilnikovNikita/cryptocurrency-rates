package models

type APIResponse struct {
	Data map[string]InstrumentData `json:"Data"`
	Err  map[string]interface{}    `json:"Err"`
}
type InstrumentData struct {
	INSTRUMENT                     string  `json:"INSTRUMENT"`
	VALUE                          float64 `json:"VALUE"`
	CURRENT_DAY_HIGH               float64 `json:"CURRENT_DAY_HIGH"`
	CURRENT_DAY_LOW                float64 `json:"CURRENT_DAY_LOW"`
	CURRENT_HOUR_CHANGE_PERCENTAGE float64 `json:"CURRENT_HOUR_CHANGE_PERCENTAGE"`
	VALUE_LAST_UPDATE_TS           int64   `json:"VALUE_LAST_UPDATE_TS"`
}
