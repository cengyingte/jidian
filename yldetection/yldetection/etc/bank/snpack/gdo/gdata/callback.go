package gdata

import (
	"encoding/json"
	"errors"
	"fmt"
	"snpack/gdo/gimage"
	"strings"
)

// type GdataCallBack func(id string, image gimage.Gimage, para any)
type GdataCallBack func(id string, image gimage.Gimage, para any) bool

func recursiveSearch(data interface{}, path []string) (interface{}, error) {
	if len(path) == 0 {
		//fmt.Printf("111 :%v\n", data)
		return data, nil
	}

	switch dt := data.(type) {
	case map[string]interface{}:
		//fmt.Printf("!!!222\n")
		if next, ok := dt[path[0]]; ok {
			// Return the string itself if no more path elements to process
			if len(path) == 1 {
				//fmt.Printf("222 : %v\n", next)
				// fmt.Printf("222 dt : %v\n", dt)
				return next, nil
			}
			return recursiveSearch(next, path[1:])
		} else {
			return nil, fmt.Errorf("path not found: %s", path[0])
		}
	case string:
		//fmt.Printf("!!!333\n")
		// Try to unmarshal the string if it's expected to be JSON
		var tempData interface{}
		if err := json.Unmarshal([]byte(dt), &tempData); err != nil {
			// Return the string itself if no more path elements to process
			if len(path) == 1 {
				//fmt.Printf("333\n")
				return dt, nil
			}
			return nil, errors.New("JSON data expected but found string that could not be parsed")
		}
		return recursiveSearch(tempData, path)
	default:
		return nil, fmt.Errorf("unexpected data type at path: %v", path)
	}
}

// findValueByPath accepts JSON data as a string and a path in the form of "key1->key2->key3".
func FindValueByPath(jsonData []byte, path string) (interface{}, error) {
	var data interface{}
	err := json.Unmarshal((jsonData), &data)
	if err != nil {
		return nil, err
	}

	pathSegments := strings.Split(path, "->")
	//fmt.Printf("pathSegments %v\n", pathSegments)
	return recursiveSearch(data, pathSegments)
}
