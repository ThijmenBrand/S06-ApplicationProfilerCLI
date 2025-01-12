// unit test for the ParseYamle utils.

package utils_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"

	"sue.com/application-profiler/utils"
)

type actionTestStruct struct {
	ActionName string                 `action_name:"action_name"`
	IsDone     bool                   `action_name:"is_done"`
	Params     map[string]interface{} `action_name:"params"`
}

type testTodoStruct struct {
	ListName string                 `yaml:"list_name"`
	MetaData map[string]interface{} `yaml:"meta_data"`
	Actions  []actionTestStruct     `yaml:"actions"`
}

// dummy type to hold all of the other dummy data
type dummies struct {
	YamlData            []byte
	YamlFileLocation    string
	ParsedYaml          testTodoStruct
	ParsedYamlMapString map[string]interface{}
}

// Create the dummy data required for the test
func getDummies() *dummies {
	// dummy Map
	rawStruct := testTodoStruct{
		ListName: "Test Todo",
		MetaData: map[string]any{
			"count":      2,
			"author":     "john doe",
			"created_at": "2021-12-12",
		},
		Actions: []actionTestStruct{
			{
				ActionName: "Action Lorem",
				IsDone:     false,
				Params: map[string]any{
					"some_thing":  "Absolute Cinema",
					"there_is":    true,
					"some_number": 123,
				},
			},
			{
				ActionName: "Action Ipsum",
				IsDone:     true,
				Params: map[string]any{
					"some_language": "Golang",
					"is_this_fun":   false,
				},
			},
		},
	}

	// Create a dummy yaml file
	yamlData, err := yaml.Marshal(rawStruct)
	checkErr(err)
	const fileloc string = "./temp_test.yaml"
	file, err := os.Create(fileloc)
	checkErr(err)
	defer file.Close()
	_, err = file.Write(yamlData)
	checkErr(err)

	// Create a dummy parsed yaml
	var parsedYaml testTodoStruct
	err = yaml.Unmarshal(yamlData, &parsedYaml)
	checkErr(err)

	// Create a dummy map-ified yaml
	var parsedYamlMapString map[string]interface{}
	err = yaml.Unmarshal(yamlData, &parsedYamlMapString)
	checkErr(err)

	return &dummies{
		YamlData:            yamlData,
		YamlFileLocation:    fileloc,
		ParsedYaml:          parsedYaml,
		ParsedYamlMapString: parsedYamlMapString,
	}
}

// removes dummy file
func (d *dummies) clearFile() {
	err := os.Remove(d.YamlFileLocation)
	checkErr(err)
}

// Test directly from the dummy file
func TestParseYamlFromFile(t *testing.T) {
	assert := assert.New(t)

	d := getDummies()
	defer d.clearFile()

	var actualDirect testTodoStruct
	utils.ParseYamlFromFile(d.YamlFileLocation, &actualDirect)
	assert.Equal(d.ParsedYaml, actualDirect, "Parsing YAML directly to the target type should match")

	var actualMapString map[string]interface{}
	utils.ParseYamlFromFile(d.YamlFileLocation, &actualMapString)
	assert.Equal(d.ParsedYamlMapString, actualMapString, "Parsing YAML to map[string]interface{} should match")
}

// Test from the given dummy path.
func TestGetValueFromPath(t *testing.T) {
	assert := assert.New(t)

	d := getDummies()
	defer d.clearFile()

	actualListName, err := utils.GetValueFromPath(d.ParsedYamlMapString, "list_name")
	checkErr(err)
	assert.Equal(d.ParsedYamlMapString["list_name"], actualListName.Interface().(string))

	actualMetadataAuthor, err := utils.GetValueFromPath(d.ParsedYamlMapString, "meta_data.author")
	checkErr(err)
	assert.Equal(d.ParsedYaml.MetaData["author"], actualMetadataAuthor.Interface().(string))

	actualMetadataCount, err := utils.GetValueFromPath(d.ParsedYamlMapString, "meta_data.count")
	checkErr(err)
	assert.Equal(d.ParsedYaml.MetaData["count"], actualMetadataCount.Interface().(int))
}

// wrapper for err != nil
func checkErr(err error) {
	if err != nil {
		panic(err)
	}
}
