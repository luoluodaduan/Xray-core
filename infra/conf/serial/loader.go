package serial

import (
	"bytes"
	"encoding/json"
	"io"

	"github.com/luoluodaduan/xray-core/common/errors"
	"github.com/luoluodaduan/xray-core/core/configpb"
	"github.com/luoluodaduan/xray-core/infra/conf"
	json_reader "github.com/luoluodaduan/xray-core/infra/conf/json"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v3"
)

// DecodeJSONConfig accepts JSON with Java/Python-style comments via json_reader.Reader.
func DecodeJSONConfig(reader io.Reader) (*conf.Config, error) {
	return DecodeJSONConfigStrict(&json_reader.Reader{Reader: reader})
}

// DecodeJSONConfigStrict reads standard RFC 8259 JSON without comment-stripping.
func DecodeJSONConfigStrict(reader io.Reader) (*conf.Config, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, errors.New("failed to read config file").Base(err)
	}
	return decodeJSON(data)
}

func decodeJSON(data []byte) (*conf.Config, error) {
	config := &conf.Config{}
	err := json.Unmarshal(data, config)
	if err == nil {
		return config, nil
	}

	var offset int64
	switch cause := errors.Cause(err).(type) {
	case *json.SyntaxError:
		offset = cause.Offset
	case *json.UnmarshalTypeError:
		offset = cause.Offset
	}
	if offset <= 0 || offset > int64(len(data)) {
		return nil, errors.New("failed to read config file").Base(err)
	}

	line, char := 1, 0
	for _, b := range data[:offset] {
		if b == '\n' {
			line++
			char = 0
		} else {
			char++
		}
	}
	return nil, errors.New("failed to read config file at line ", line, " char ", char).Base(err)
}

func LoadJSONConfig(reader io.Reader) (*configpb.Config, error) {
	jsonConfig, err := DecodeJSONConfig(reader)
	if err != nil {
		return nil, err
	}

	pbConfig, err := jsonConfig.Build()
	if err != nil {
		return nil, errors.New("failed to parse json config").Base(err)
	}

	return pbConfig, nil
}

// DecodeTOMLConfig reads from reader and decode the config into *conf.Config
// using github.com/pelletier/go-toml/v2 and map to convert toml to json.
func DecodeTOMLConfig(reader io.Reader) (*conf.Config, error) {
	tomlFile, err := io.ReadAll(reader)
	if err != nil {
		return nil, errors.New("failed to read config file").Base(err)
	}

	configMap := make(map[string]interface{})
	if err := toml.Unmarshal(tomlFile, &configMap); err != nil {
		return nil, errors.New("failed to convert toml to map").Base(err)
	}

	jsonFile, err := json.Marshal(&configMap)
	if err != nil {
		return nil, errors.New("failed to convert map to json").Base(err)
	}

	return decodeJSON(jsonFile)
}

func LoadTOMLConfig(reader io.Reader) (*configpb.Config, error) {
	tomlConfig, err := DecodeTOMLConfig(reader)
	if err != nil {
		return nil, err
	}

	pbConfig, err := tomlConfig.Build()
	if err != nil {
		return nil, errors.New("failed to parse toml config").Base(err)
	}

	return pbConfig, nil
}

// DecodeYAMLConfig reads from reader and decode the config into *conf.Config
// using go.yaml.in/yaml/v3 to convert yaml to json.
func DecodeYAMLConfig(reader io.Reader) (*conf.Config, error) {
	yamlFile, err := io.ReadAll(reader)
	if err != nil {
		return nil, errors.New("failed to read config file").Base(err)
	}

	decoder := yaml.NewDecoder(bytes.NewReader(yamlFile))
	var doc any
	if err := decoder.Decode(&doc); err != nil {
		if err == io.EOF {
			return decodeJSON([]byte("{}"))
		}
		return nil, errors.New("failed to decode yaml").Base(err)
	}

	// Reject multi-document YAML streams.
	var extra any
	switch err := decoder.Decode(&extra); err {
	case io.EOF:
	case nil:
		return nil, errors.New("expected a single YAML document")
	default:
		return nil, errors.New("failed to convert yaml to json").Base(err)
	}

	jsonFile, err := json.Marshal(doc)
	if err != nil {
		return nil, errors.New("failed to convert yaml to json").Base(err)
	}

	return decodeJSON(jsonFile)
}

func LoadYAMLConfig(reader io.Reader) (*configpb.Config, error) {
	yamlConfig, err := DecodeYAMLConfig(reader)
	if err != nil {
		return nil, err
	}

	pbConfig, err := yamlConfig.Build()
	if err != nil {
		return nil, errors.New("failed to parse yaml config").Base(err)
	}

	return pbConfig, nil
}
