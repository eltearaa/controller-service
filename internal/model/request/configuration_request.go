package request

import (
	"encoding/json"

	"gorm.io/datatypes"
)

type CreateConfiguration struct {
	URL string `json:"url" validate:"required,url"`
}

func (ccr *CreateConfiguration) ToJSON() (resultJSON datatypes.JSON, err error) {
	resultJSON, err = json.Marshal(ccr)
	return
}
