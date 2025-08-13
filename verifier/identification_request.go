// SPDX-License-Identifier: EUPL-1.2

package verifier

type IdentificationData struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name"`
	Purpose    string                 `json:"purpose"`
	Algorithms []string               `json:"algorithms"`
	Fields     []IdentificationFields `json:"fields"`
}

type IdentificationFields struct {
	Key            string `json:"key"`
	IntentToRetain bool   `json:"intentToRetain"`
}
