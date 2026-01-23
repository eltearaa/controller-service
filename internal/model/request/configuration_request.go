package request

import (
	"encoding/json"

	"gorm.io/datatypes"
)

type CreateConfigurationRequest struct {
	URL string `json:"url" validate:"required,url"`
}

func (ccr *CreateConfigurationRequest) ToJSON() (resultJSON datatypes.JSON, err error) {
	resultJSON, err = json.Marshal(ccr)
	return
}
