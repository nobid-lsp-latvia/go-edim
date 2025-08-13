// SPDX-License-Identifier: EUPL-1.2

package verifier

type PrepareRequest struct {
	Type                   string                  `json:"type"`
	IDTokenType            string                  `json:"id_token_type,omitempty"`
	Nonce                  string                  `json:"nonce"`
	PresentationDefinition *PresentationDefinition `json:"presentation_definition"`
}

type PresentationDefinition struct {
	ID               string             `json:"id"`
	InputDescriptors []InputDescriptors `json:"input_descriptors"`
}

type InputDescriptors struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Purpose     string       `json:"purpose"`
	Constraints *Constraints `json:"constraints"`
	Format      *Format      `json:"format"`
}

type Format struct {
	MsoMdoc *MsoMdoc `json:"mso_mdoc"`
}

type MsoMdoc struct {
	Alg []string `json:"alg"`
}

type Constraints struct {
	Fields []Field `json:"fields"`
}

type Field struct {
	Path           []string `json:"path"`
	IntentToRetain bool     `json:"intent_to_retain"`
}

type PrepareResponse struct {
	TransactionID  string `json:"transaction_id"`
	ClientID       string `json:"client_id"`
	RequestURI     string `json:"request_uri"`
	PresentationID string `json:"presentation_id"`
}

type PrepareResponseLink struct {
	Link           string `json:"link"`
	PresentationID string `json:"presentation_id"`
}
