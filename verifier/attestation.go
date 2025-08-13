// SPDX-License-Identifier: EUPL-1.2

package verifier

type Attestation struct {
	DocType    string                 `json:"docType"`
	Attributes map[string]interface{} `json:"attributes"`
}
