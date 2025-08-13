// SPDX-License-Identifier: EUPL-1.2

package verifier

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/nobid-lsp-latvia/go-edim"

	"azugo.io/azugo"
	"azugo.io/core/cache"
)

type BackendClient struct {
	config *Configuration
	ch     cache.Instance[[]IdentificationData]
	mu     sync.Mutex
}

type CacheProvider interface {
	Cache() *cache.Cache
}

const storeCache = "edim-verify"

func NewVerifierBackendClient(app CacheProvider, config *Configuration) (*BackendClient, error) {
	ch, err := cache.Create[[]IdentificationData](app.Cache(), storeCache, cache.DefaultTTL(config.PresentTTL))
	if err != nil {
		return nil, fmt.Errorf("failed to initialize verifier: %w", err)
	}

	return &BackendClient{
		config: config,
		ch:     ch,
	}, nil
}

func (c *BackendClient) GenerateCredentialOffer(ctx *azugo.Context, identificationData []IdentificationData) (*PrepareResponse, error) {
	client := ctx.HTTPClient().WithBaseURL(strings.TrimSuffix(c.config.URL, "/"))

	res := &PrepareResponse{}

	request := prepareData(identificationData)

	err := client.PostJSON("/ui/presentations", request, res)
	if err != nil {
		return nil, fmt.Errorf("failed to call generate credential: %w", err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	err = c.ch.Set(ctx, res.PresentationID, identificationData)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (c *BackendClient) GenerateCredentialOfferRaw(ctx *azugo.Context, request PrepareRequest) (*PrepareResponse, error) {
	client := ctx.HTTPClient().WithBaseURL(strings.TrimSuffix(c.config.URL, "/"))

	res := &PrepareResponse{}

	err := client.PostJSON("/ui/presentations", request, res)
	if err != nil {
		return nil, fmt.Errorf("failed to call generate credential: %w", err)
	}

	return res, nil
}

func (c *BackendClient) PresentWait(ctx *azugo.Context, presentID string) ([]Attestation, error) {
	respPresent := &Presentation{}

	var err error
	for range c.config.PresentRetries {
		respPresent, err = c.present(ctx, presentID)
		if err == nil {
			break
		}

		time.Sleep(time.Duration(c.config.PresentWaitInSeconds) * time.Second)
	}

	if err != nil {
		return nil, err
	}

	output, err := DecodePresentation(respPresent)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	origReq, err := c.ch.Get(ctx, presentID)
	if err != nil {
		return nil, err
	}

	err = checkRequiredFields(origReq, output)
	if err != nil {
		return nil, err
	}

	return output, nil
}

func (c *BackendClient) Present(ctx *azugo.Context, presentID string) ([]Attestation, error) {
	respPresent, err := c.present(ctx, presentID)
	if err != nil {
		return nil, err
	}

	output, err := DecodePresentation(respPresent)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	origReq, err := c.ch.Get(ctx, presentID)
	if err != nil {
		return nil, err
	}

	err = checkRequiredFields(origReq, output)
	if err != nil {
		return nil, err
	}

	return output, nil
}

func (c *BackendClient) present(ctx *azugo.Context, presentID string) (*Presentation, error) {
	client := ctx.HTTPClient().WithBaseURL(strings.TrimSuffix(c.config.URL, "/"))

	res := &Presentation{}

	err := client.GetJSON("/ui/presentations/"+presentID, res)
	if err != nil {
		return nil, fmt.Errorf("failed to call present: %w", err)
	}

	return res, nil
}

func checkRequiredFields(request []IdentificationData, response []Attestation) error {
	multiErr := &edim.MultiError{}

	for _, req := range request {
		attributes, err := findAttributes(response, req.ID)
		if err != nil {
			multiErr.Add(err)

			continue
		}

		err = compareFields(req.Fields, attributes)
		if err != nil {
			multiErr.Add(err)

			continue
		}
	}

	if len(multiErr.Errors) > 0 {
		return multiErr
	}

	return nil
}

func compareFields(request []IdentificationFields, response map[string]interface{}) error {
	for _, req := range request {
		if !req.IntentToRetain {
			continue
		}

		if value, ok := response[req.Key]; !ok || value == nil {
			return fmt.Errorf("%q not found", req.Key)
		}
	}

	return nil
}

func findAttributes(attestations []Attestation, key string) (map[string]interface{}, error) {
	for _, attestation := range attestations {
		if attributes, ok := attestation.Attributes[key]; ok {
			if attrMap, ok := attributes.(map[string]interface{}); ok {
				return attrMap, nil
			}
		}
	}

	return nil, fmt.Errorf("%q not found", key)
}
