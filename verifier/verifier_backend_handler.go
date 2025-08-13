// SPDX-License-Identifier: EUPL-1.2

package verifier

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
)

func DecodePresentation(presentationData *Presentation) ([]Attestation, error) {
	first := presentationData.VpToken[0]

	decodedBytes, err := base64.RawURLEncoding.DecodeString(first)
	if err != nil {
		return nil, err
	}

	decodedData := decodeCborData(decodedBytes)

	documents, ok := decodedData["documents"].([]interface{})
	if !ok {
		return nil, errors.New("type assertion for documents failed")
	}

	if len(documents) == 1 {
		firstDoc := documents[0]
		convertedFirstDoc := convertInterfaceToMapString(firstDoc)

		return []Attestation{
			extractAttestationSingle(convertedFirstDoc),
		}, err
	}

	attestations := make([]Attestation, 0, len(documents))
	for _, doc := range documents {
		attestations = append(attestations, extractAttestationSingle(convertInterfaceToMapString(doc)))
	}

	return attestations, nil
}

func elementAsString(value interface{}) string {
	return fmt.Sprintf("%v", value)
}

func extractAttestationSingle(document map[string]interface{}) Attestation {
	issuerSigned := convertInterfaceToMapString(document["issuerSigned"])
	namespaces := convertInterfaceToMapString(issuerSigned["nameSpaces"])

	docAttributes := make(map[string]interface{})

	for _, namespace := range namespaces {
		namespaceList, ok := namespace.([]interface{})
		if !ok {
			continue
		}

		for _, element := range namespaceList {
			item, ok := element.(cbor.Tag)
			if !ok {
				continue
			}

			contentBytes, ok := item.Content.([]byte)
			if !ok {
				continue
			}

			decodedElement := decodeCborData(contentBytes)

			attrName, ok := decodedElement["elementIdentifier"].(string)
			if !ok {
				continue
			}

			attrValue := elementAsString(decodedElement["elementValue"])

			if strings.Contains(attrName, "_date") {
				docAttributes[attrName] = parseDate(attrValue)
			} else {
				docAttributes[attrName] = attrValue
			}
		}
	}

	docType, ok := document["docType"].(string)
	if !ok {
		return Attestation{} // or handle the error appropriately
	}

	attributes := map[string]interface{}{
		docType: docAttributes,
	}

	docType, ok = document["docType"].(string)
	if !ok {
		return Attestation{} // or handle the error appropriately
	}

	return Attestation{
		DocType:    docType,
		Attributes: attributes,
	}
}

func decodeCborData(data []byte) map[string]interface{} {
	var decodedData map[string]interface{}

	err := cbor.Unmarshal(data, &decodedData)
	if err != nil {
		log.Fatalf("Failed to decode CBOR data: %v", err)
	}

	return decodedData
}

func convertInterfaceToMapString(data interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	dataMap, ok := data.(map[interface{}]interface{})
	if !ok {
		return nil
	}

	for key, value := range dataMap {
		strKey, ok := key.(string)
		if !ok {
			continue
		}

		result[strKey] = value
	}

	return result
}

func parseDate(dateStr string) int64 {
	// Example date parsing, adjust format as needed
	const layout = "2006-01-02"

	dateStr = strings.Trim(dateStr, "{}")

	parts := strings.Split(dateStr, " ")
	if len(parts) == 2 {
		date, err := time.Parse(layout, parts[1])
		if err == nil {
			return date.Unix() * 1000
		}
	}

	return 0
}

func prepareData(identifications []IdentificationData) *PrepareRequest {
	result := &PrepareRequest{
		Type:  "vp_token",
		Nonce: uuid.NewString(),
		PresentationDefinition: &PresentationDefinition{
			ID:               uuid.NewString(),
			InputDescriptors: nil,
		},
	}

	inputDescriptors := make([]InputDescriptors, 0, len(identifications))

	for _, identification := range identifications {
		var fields []Field

		for _, field := range identification.Fields {
			fields = append(fields, Field{
				Path: []string{
					fmt.Sprintf("$['%s']['%s']", identification.ID,
						field.Key),
				},
				IntentToRetain: field.IntentToRetain,
			})
		}

		inputDescriptors = append(inputDescriptors, InputDescriptors{
			ID:          identification.ID,
			Name:        identification.Name,
			Purpose:     identification.Purpose,
			Constraints: &Constraints{Fields: fields},
			Format: &Format{
				MsoMdoc: &MsoMdoc{
					Alg: identification.Algorithms,
				},
			},
		})
	}

	result.PresentationDefinition.InputDescriptors = inputDescriptors

	return result
}
