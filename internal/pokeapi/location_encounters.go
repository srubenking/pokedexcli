package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetAreaInfo(areaName string) (RespAreaInfo, error) {
	url := baseURL + "/location-area/" + areaName

	if data, ok := c.cache.Get(url); ok {
		areaInfoResp := RespAreaInfo{}
		err := json.Unmarshal(data, &areaInfoResp)
		if err != nil {
			return RespAreaInfo{}, err
		}

		return areaInfoResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespAreaInfo{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespAreaInfo{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespAreaInfo{}, err
	}

	areaInfoResp := RespAreaInfo{}
	err = json.Unmarshal(data, &areaInfoResp)
	if err != nil {
		return RespAreaInfo{}, err
	}

	c.cache.Add(url, data)
	return areaInfoResp, nil
}
