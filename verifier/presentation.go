// SPDX-License-Identifier: EUPL-1.2

package verifier

type Presentation struct {
	VpToken                []string                `json:"vp_token"`
	PresentationSubmission *PresentationSubmission `json:"presentation_submission"`
}

type PresentationSubmission struct {
	ID            string           `json:"id"`
	DefinitionID  string           `json:"definition_id"`
	DescriptorMap *[]DescriptorMap `json:"descriptor_map"`
}

type DescriptorMap struct {
	ID     string `json:"id"`
	Format string `json:"format"`
	Path   string `json:"path"`
}
