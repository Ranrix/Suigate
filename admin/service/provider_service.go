package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"sui-admin/models"
	"sui-admin/repository"
	util "sui-admin/utils"
)

var ErrProviderNotFound = errors.New("provider not found")

type ProviderCreateParams struct {
	Name       string
	Protocol   string
	Endpoint   string
	Enabled    bool
	Credential string
}

type ProviderUpdateParams struct {
	Name       *string
	Protocol   *string
	Endpoint   *string
	Enabled    *bool
	Credential *string
}

func ListAIProviders() ([]models.ProviderView, error) {
	providers, err := repository.ListAIProviders()
	if err != nil {
		return nil, err
	}
	views := make([]models.ProviderView, 0, len(providers))
	for _, provider := range providers {
		views = append(views, providerView(provider))
	}
	return views, nil
}

func CreateAIProvider(params ProviderCreateParams) (models.ProviderView, error) {
	name, protocol, endpoint, err := validateProviderFields(params.Name, params.Protocol, params.Endpoint)
	if err != nil {
		return models.ProviderView{}, err
	}
	var ciphertext, nonce []byte
	if strings.TrimSpace(params.Credential) != "" {
		ciphertext, nonce, err = util.EncryptProviderCredential(params.Credential)
		if err != nil {
			return models.ProviderView{}, err
		}
	}
	id, err := newProviderID()
	if err != nil {
		return models.ProviderView{}, err
	}
	provider := models.AIProvider{
		ID: id, Name: name, Protocol: protocol, Endpoint: endpoint,
		Enabled: params.Enabled, CredentialCiphertext: ciphertext, CredentialNonce: nonce,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if err := repository.CreateAIProvider(&provider); err != nil {
		return models.ProviderView{}, err
	}
	return providerView(provider), nil
}

func UpdateAIProvider(id string, params ProviderUpdateParams) (models.ProviderView, error) {
	provider, err := repository.GetAIProvider(id)
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return models.ProviderView{}, ErrProviderNotFound
		}
		return models.ProviderView{}, err
	}
	name, protocol, endpoint := provider.Name, provider.Protocol, provider.Endpoint
	if params.Name != nil {
		name = *params.Name
	}
	if params.Protocol != nil {
		protocol = *params.Protocol
	}
	if params.Endpoint != nil {
		endpoint = *params.Endpoint
	}
	name, protocol, endpoint, err = validateProviderFields(name, protocol, endpoint)
	if err != nil {
		return models.ProviderView{}, err
	}
	updates := map[string]interface{}{"name": name, "protocol": protocol, "endpoint": endpoint}
	if params.Enabled != nil {
		updates["enabled"] = *params.Enabled
	}
	if params.Credential != nil {
		if strings.TrimSpace(*params.Credential) == "" {
			updates["credential_ciphertext"] = nil
			updates["credential_nonce"] = nil
		} else {
			ciphertext, nonce, encryptErr := util.EncryptProviderCredential(*params.Credential)
			if encryptErr != nil {
				return models.ProviderView{}, encryptErr
			}
			updates["credential_ciphertext"] = ciphertext
			updates["credential_nonce"] = nonce
		}
	}
	if err := repository.UpdateAIProvider(id, updates); err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return models.ProviderView{}, ErrProviderNotFound
		}
		return models.ProviderView{}, err
	}
	provider, err = repository.GetAIProvider(id)
	if err != nil {
		return models.ProviderView{}, err
	}
	return providerView(*provider), nil
}

func DeleteAIProvider(id string) error {
	if err := repository.DeleteAIProvider(id); err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return ErrProviderNotFound
		}
		return err
	}
	return nil
}

func TestAIProvider(id string) (models.ProviderTestResult, error) {
	provider, err := repository.GetAIProvider(id)
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return models.ProviderTestResult{}, ErrProviderNotFound
		}
		return models.ProviderTestResult{}, err
	}
	credential, err := util.DecryptProviderCredential(provider.CredentialCiphertext, provider.CredentialNonce)
	if err != nil {
		return models.ProviderTestResult{}, err
	}
	path := "/models"
	if provider.Protocol == "ollama" {
		path = "/api/tags"
	}
	endpoint := strings.TrimRight(provider.Endpoint, "/") + path
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return models.ProviderTestResult{}, fmt.Errorf("构造连接请求失败")
	}
	if credential != "" {
		req.Header.Set("Authorization", "Bearer "+credential)
	}
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	started := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return models.ProviderTestResult{}, fmt.Errorf("连接失败：请确认 Endpoint、网络和 TLS 配置")
	}
	defer resp.Body.Close()
	result := models.ProviderTestResult{OK: resp.StatusCode >= 200 && resp.StatusCode < 300, LatencyMs: time.Since(started).Milliseconds(), DiscoveredModels: []string{}}
	if !result.OK {
		return result, fmt.Errorf("Provider 返回 HTTP %d", resp.StatusCode)
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil || len(bodyBytes) > 1<<20 {
		return models.ProviderTestResult{}, errors.New("Provider 返回内容超过限制或无法读取")
	}
	if provider.Protocol == "ollama" {
		var body struct {
			Models []struct {
				Name string `json:"name"`
			} `json:"models"`
		}
		if err := json.Unmarshal(bodyBytes, &body); err != nil {
			return models.ProviderTestResult{}, fmt.Errorf("连接成功，但无法读取 Ollama 模型列表")
		}
		for _, model := range body.Models {
			result.DiscoveredModels = append(result.DiscoveredModels, model.Name)
		}
	} else {
		var body struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := json.Unmarshal(bodyBytes, &body); err != nil {
			return models.ProviderTestResult{}, fmt.Errorf("连接成功，但无法读取 OpenAI 兼容模型列表")
		}
		for _, model := range body.Data {
			result.DiscoveredModels = append(result.DiscoveredModels, model.ID)
		}
	}
	return result, nil
}

func validateProviderFields(name, protocol, endpoint string) (string, string, string, error) {
	name = strings.TrimSpace(name)
	protocol = strings.ToLower(strings.TrimSpace(protocol))
	endpoint = strings.TrimSpace(endpoint)
	if name == "" {
		return "", "", "", errors.New("Provider 名称不能为空")
	}
	if protocol != "openai-compatible" && protocol != "ollama" {
		return "", "", "", errors.New("协议类型仅支持 openai-compatible 或 ollama")
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", "", "", errors.New("Endpoint 必须是有效的 HTTP/HTTPS 基础地址，且不能包含账号、查询参数或片段")
	}
	return name, protocol, strings.TrimRight(endpoint, "/"), nil
}

func providerView(provider models.AIProvider) models.ProviderView {
	return models.ProviderView{
		ID: provider.ID, Name: provider.Name, Protocol: provider.Protocol, Endpoint: provider.Endpoint,
		Enabled: provider.Enabled, CredentialConfigured: len(provider.CredentialCiphertext) > 0,
		CreatedAt: provider.CreatedAt, UpdatedAt: provider.UpdatedAt,
	}
}

func newProviderID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return "prov_" + hex.EncodeToString(raw), nil
}
