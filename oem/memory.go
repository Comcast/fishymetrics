/*
 * Copyright 2024 Comcast Cable Communications Management, LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package oem

// /redfish/v1/Systems/XXXXX/Memory/DIMM_X1

// MemoryMetrics is the top level json object for a Memory DIMMs metadata
type MemoryMetrics struct {
	Id               string           `json:"Id"`
	Name             string           `json:"Name"`
	DeviceLocator    string           `json:"DeviceLocator"`
	Location         PhysicalLocation `json:"Location"`
	CapacityMiB      interface{}      `json:"CapacityMiB"`
	SizeMB           interface{}      `json:"SizeMB"`
	Manufacturer     string           `json:"Manufacturer"`
	MemoryDeviceType string           `json:"MemoryDeviceType"`
	PartNumber       string           `json:"PartNumber"`
	Status           interface{}      `json:"Status"`
	DIMMStatus       string           `json:"DIMMStatus"`
}
