package parsers

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"os"
	"strings"

	"geoip-indonesia-ipv4/src/models"
)

// CloudProviderParser khusus untuk AWS, GCP, Oracle, Azure JSON format
type CloudProviderParser struct {
	Provider string // "aws", "gcp", "oracle", "azure"
	Region   string // Region filter: "ap-southeast-3", "asia-southeast2", etc.
}

func (p *CloudProviderParser) Format() models.FileFormat { return models.FormatJSON }

func (p *CloudProviderParser) Inspect(path string, sampleSize int) (models.InspectionResult, error) {
	if sampleSize <= 0 {
		sampleSize = 500
	}
	
	res := models.InspectionResult{
		Format:   models.FormatJSON,
		Readable: true,
	}

	records, schemaDesc, err := p.parseCloudJSON(path, sampleSize)
	if err != nil {
		res.Readable = false
		return res, err
	}

	res.SchemaDescription = schemaDesc
	res.HasIPData = true
	res.HasCountryMapping = true // Cloud providers implicitly map to country via region
	res.HasIDRecords = true      // If we're parsing Indonesia regions

	for _, r := range records {
		res.SampledRecords++
		if r.Prefix != "" {
			if pfx, err := netip.ParsePrefix(r.Prefix); err == nil {
				if pfx.Addr().Is4() {
					res.HasIPv4 = true
					res.IPv4Records++
					res.IDRecords++
				} else {
					res.HasIPv6 = true
					res.IPv6Records++
				}
			} else {
				res.InvalidRecords++
			}
		}
	}

	res.SchemaValid = res.HasIPData && res.IPv4Records > 0
	return res, nil
}

func (p *CloudProviderParser) Parse(path string, src models.SourceConfig) ([]models.RawRecord, error) {
	records, _, err := p.parseCloudJSON(path, 0)
	if err != nil {
		return nil, err
	}

	// Assign source metadata
	for i := range records {
		records[i].SourceID = src.ID
		records[i].SourceRole = src.Role
		records[i].Category = src.Category
		records[i].SourceFile = path
		records[i].CountryCode = "ID" // Indonesia
	}

	return records, nil
}

func (p *CloudProviderParser) parseCloudJSON(path string, limit int) ([]models.RawRecord, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("read cloud JSON %q: %w", path, err)
	}

	switch p.Provider {
	case "aws":
		return p.parseAWS(data, limit)
	case "gcp":
		return p.parseGCP(data, limit)
	case "oracle":
		return p.parseOracle(data, limit)
	case "azure":
		return p.parseAzure(data, limit)
	default:
		return nil, "", fmt.Errorf("unsupported cloud provider: %s", p.Provider)
	}
}

// parseAWS parses AWS ip-ranges.json format
// Filter by region: ap-southeast-3 (Jakarta)
func (p *CloudProviderParser) parseAWS(data []byte, limit int) ([]models.RawRecord, string, error) {
	var awsData struct {
		SyncToken  string `json:"syncToken"`
		CreateDate string `json:"createDate"`
		Prefixes   []struct {
			IPPrefix           string `json:"ip_prefix"`
			Region             string `json:"region"`
			Service            string `json:"service"`
			NetworkBorderGroup string `json:"network_border_group"`
		} `json:"prefixes"`
		IPv6Prefixes []struct {
			IPv6Prefix         string `json:"ipv6_prefix"`
			Region             string `json:"region"`
			Service            string `json:"service"`
			NetworkBorderGroup string `json:"network_border_group"`
		} `json:"ipv6_prefixes"`
	}

	if err := json.Unmarshal(data, &awsData); err != nil {
		return nil, "", fmt.Errorf("parse AWS JSON: %w", err)
	}

	var records []models.RawRecord
	targetRegion := p.Region
	if targetRegion == "" {
		targetRegion = "ap-southeast-3" // Default Jakarta
	}

	for _, prefix := range awsData.Prefixes {
		if prefix.Region == targetRegion {
			records = append(records, models.RawRecord{
				Prefix:      prefix.IPPrefix,
				CountryCode: "ID",
			})
			if limit > 0 && len(records) >= limit {
				break
			}
		}
	}

	schemaDesc := fmt.Sprintf("AWS IP Ranges JSON (region: %s, found %d IPv4 prefixes)", targetRegion, len(records))
	return records, schemaDesc, nil
}

// parseGCP parses GCP cloud.json format
// Filter by scope: asia-southeast2 (Jakarta)
func (p *CloudProviderParser) parseGCP(data []byte, limit int) ([]models.RawRecord, string, error) {
	var gcpData struct {
		SyncToken    string `json:"syncToken"`
		CreationTime string `json:"creationTime"`
		Prefixes     []struct {
			IPv4Prefix string `json:"ipv4Prefix"`
			IPv6Prefix string `json:"ipv6Prefix"`
			Service    string `json:"service"`
			Scope      string `json:"scope"`
		} `json:"prefixes"`
	}

	if err := json.Unmarshal(data, &gcpData); err != nil {
		return nil, "", fmt.Errorf("parse GCP JSON: %w", err)
	}

	var records []models.RawRecord
	targetScope := p.Region
	if targetScope == "" {
		targetScope = "asia-southeast2" // Default Jakarta
	}

	for _, prefix := range gcpData.Prefixes {
		if prefix.Scope == targetScope && prefix.IPv4Prefix != "" {
			records = append(records, models.RawRecord{
				Prefix:      prefix.IPv4Prefix,
				CountryCode: "ID",
			})
			if limit > 0 && len(records) >= limit {
				break
			}
		}
	}

	schemaDesc := fmt.Sprintf("GCP IP Ranges JSON (scope: %s, found %d IPv4 prefixes)", targetScope, len(records))
	return records, schemaDesc, nil
}

// parseOracle parses Oracle public_ip_ranges.json format
// Filter by region: ap-batam-1 (Indonesia North)
func (p *CloudProviderParser) parseOracle(data []byte, limit int) ([]models.RawRecord, string, error) {
	var oracleData struct {
		LastUpdatedTimestamp string `json:"last_updated_timestamp"`
		Regions              []struct {
			Region string `json:"region"`
			CIDRs  []struct {
				CIDR string   `json:"cidr"`
				Tags []string `json:"tags"`
			} `json:"cidrs"`
		} `json:"regions"`
	}

	if err := json.Unmarshal(data, &oracleData); err != nil {
		return nil, "", fmt.Errorf("parse Oracle JSON: %w", err)
	}

	var records []models.RawRecord
	targetRegion := p.Region
	if targetRegion == "" {
		targetRegion = "ap-batam-1" // Default Indonesia North
	}

	for _, region := range oracleData.Regions {
		if region.Region == targetRegion {
			for _, cidr := range region.CIDRs {
				// Check if IPv4
				if pfx, err := netip.ParsePrefix(cidr.CIDR); err == nil && pfx.Addr().Is4() {
					records = append(records, models.RawRecord{
						Prefix:      cidr.CIDR,
						CountryCode: "ID",
					})
					if limit > 0 && len(records) >= limit {
						break
					}
				}
			}
			break
		}
	}

	schemaDesc := fmt.Sprintf("Oracle Cloud IP Ranges JSON (region: %s, found %d IPv4 prefixes)", targetRegion, len(records))
	return records, schemaDesc, nil
}

// parseAzure parses Azure ServiceTags_Public_*.json format
// Filter by name: AzureCloud.indonesiacentral
func (p *CloudProviderParser) parseAzure(data []byte, limit int) ([]models.RawRecord, string, error) {
	var azureData struct {
		ChangeNumber int `json:"changeNumber"`
		Cloud        string `json:"cloud"`
		Values       []struct {
			Name       string `json:"name"`
			ID         string `json:"id"`
			Properties struct {
				ChangeNumber    int      `json:"changeNumber"`
				Region          string   `json:"region"`
				Platform        string   `json:"platform"`
				SystemService   string   `json:"systemService"`
				AddressPrefixes []string `json:"addressPrefixes"`
			} `json:"properties"`
		} `json:"values"`
	}

	if err := json.Unmarshal(data, &azureData); err != nil {
		return nil, "", fmt.Errorf("parse Azure JSON: %w", err)
	}

	var records []models.RawRecord
	targetName := p.Region
	if targetName == "" {
		targetName = "indonesiacentral" // Default
	}

	for _, value := range azureData.Values {
		// Match AzureCloud.indonesiacentral or just indonesiacentral
		if strings.Contains(strings.ToLower(value.Name), targetName) ||
			strings.Contains(strings.ToLower(value.Properties.Region), targetName) {
			
			for _, prefix := range value.Properties.AddressPrefixes {
				// Check if IPv4
				if pfx, err := netip.ParsePrefix(prefix); err == nil && pfx.Addr().Is4() {
					records = append(records, models.RawRecord{
						Prefix:      prefix,
						CountryCode: "ID",
					})
					if limit > 0 && len(records) >= limit {
						break
					}
				}
			}
		}
	}

	schemaDesc := fmt.Sprintf("Azure Service Tags JSON (region: %s, found %d IPv4 prefixes)", targetName, len(records))
	return records, schemaDesc, nil
}
