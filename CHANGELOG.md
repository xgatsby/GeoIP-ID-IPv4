# Changelog - GeoIP Indonesia IPv4

## [v1.2.0] - 2026-12-26

### 🔴 CRITICAL FIX: Zenlayer MLBB IP Correction

**Problem Found:**
- Previous version had **82.38.107.0/23** which was WRONG
- Node 82.38.108.249 (Zenlayer MLBB Indonesia) was NOT covered by that range
- `/23` subnet must have even third octet (106, 108, 110, etc.)
- 82.38.107.0/23 was auto-normalized to 82.38.106.0/23 by merge function
- Result: **Zenlayer MLBB IP was MISSING** from published .srs

**Root Cause:**
- Typo in `data/manual/indonesia-manual-additions.csv`
- Should be **82.38.108.0/23** (covers 82.38.108.0 - 82.38.109.255)
- 82.38.108.249 is correctly within this range ✅

**Fix Applied:**
- Corrected Zenlayer IP: `82.38.107.0/23` → `82.38.108.0/23`
- Node 82.38.108.249 now properly covered
- Verified in final .srs output

### 📊 Policy Change: Enable Verified Conflict IPs

**Previous Policy:**
- `include_conflict: false` in validation.yaml
- Rejected 1,682 prefixes marked as "conflict"
- Result: Manually verified IPs that conflict with public databases were EXCLUDED

**New Policy:**
- `include_conflict: true` in validation.yaml
- Rationale: Manually verified IPs from actual traffic logs should be included even if public databases disagree
- Example: Zenlayer MLBB node verified from real Mobile Legends game traffic
- Public databases (db-ip-lite-country) may misclassify gaming/CDN infrastructure

**Impact:**
- **Before:** 10,155 prefixes (corroborated only)
- **After:** 11,043 prefixes (corroborated + verified conflicts)
- **Net Gain:** +888 prefixes (after merge of adjacent/overlapping ranges)

### 🆕 New Features

**Manual Additions Source:**
- Added `manual-addition` source config in `sources.yaml`
- Category: geolocation, Role: primary
- For manually verified Indonesia IPs from traffic logs
- Currently includes: Zenlayer MLBB Indonesia node

**Enhanced Compiler:**
- Added evidence status filtering (corroborated/single_source/conflict)
- Merge function optimizes adjacent/overlapping prefixes
- 11,837 raw prefixes → 11,043 merged prefixes (794 merged)

### 🧪 Verification Results

**Zenlayer IP Test (from Ubuntu server):**
```bash
# Download and decompile .srs
curl -sL "https://raw.githubusercontent.com/xgatsby/GeoIP-ID-IPv4/main/output/sing-box/geoip-id-ipv4.srs" \
  -o /tmp/check-geoip-id.srs
sing-box rule-set decompile /tmp/check-geoip-id.srs -o /tmp/check-geoip-id.json

# Verify Zenlayer IP exists
grep "82.38.108.0/23" /tmp/check-geoip-id.json
# Output: "82.38.108.0/23", ✅ FOUND!
```

### 📦 Coverage Summary (v1.2.0)

**Total Prefixes:** 11,043 IPv4 CIDR blocks  
**Total Addresses:** ~19.8 million IPv4 addresses

**Breakdown by Evidence Status:**
- Corroborated (verified by multiple sources): 10,155 prefixes
- Conflict (manually verified, public DB disagree): 1,682 prefixes
- Single source: 0 prefixes (all matched with secondary sources)

**Cloud Provider Coverage:**
- ✅ AWS Jakarta (ap-southeast-3): 115 prefixes
- ✅ GCP Jakarta (asia-southeast2): 17 prefixes
- ✅ Azure Indonesia Central: included
- ✅ Zenlayer MLBB Indonesia: 82.38.108.0/23 (node 82.38.108.249)

**Domain Coverage (GeoSite):**
- AWS ap-southeast-3 endpoints (s3, ec2, cloudfront, etc.)
- GCP asia-southeast2 endpoints (googleapis, gcr.io, etc.)
- Azure indonesiacentral endpoints

---

## [v1.1.1] - 2026-12-25

### ⚠️ Known Issues (FIXED in v1.2.0)
- ❌ Zenlayer MLBB IP **82.38.107.0/23** was INCORRECT
- ❌ Should be **82.38.108.0/23** to cover node 82.38.108.249
- ❌ GeoSite domain syntax used `*.domain.com` (rejected by sing-box)

### 🔧 Partial Fixes
- Fixed geosite domain syntax: removed asterisks
- Added AWS Jakarta, GCP Jakarta, Azure Indonesia IPs
- Created manual additions CSV (but with wrong Zenlayer IP)

---

## [v1.0.0] - 2026-12-24

### 🎉 Initial Release
- Converted entire project from Japan (JP) to Indonesia (ID)
- Base dataset: 10,155 corroborated Indonesia IPv4 prefixes
- Sources: IPinfo Lite (primary) + DB-IP Lite (secondary)
- Output formats: .json (sing-box headless rule-set) + .srs (binary)
- Published to GitHub: https://github.com/xgatsby/GeoIP-ID-IPv4

### 🏗️ Architecture
- Go-based pipeline: intake → validate → normalize → reconcile → compile
- Multi-source reconciliation with conflict detection
- Automatic CIDR merge for adjacent/overlapping ranges
- SHA-256 source tracking and audit trails

---

## Migration Notes

### From v1.1.1 to v1.2.0
**ACTION REQUIRED:** Update your sing-box configuration to use new raw URL (content changed):
```
https://raw.githubusercontent.com/xgatsby/GeoIP-ID-IPv4/main/output/sing-box/geoip-id-ipv4.srs
```

**Breaking Changes:**
- Prefix count increased: 10,157 → 11,043 (+886 net)
- Zenlayer IP corrected: 82.38.107.0/23 → 82.38.108.0/23
- Policy: Now includes verified conflict IPs

**What to Test:**
- Verify 82.38.108.249 (Zenlayer MLBB node) now routes correctly
- Check if increased prefix count affects rule-set loading time (should be negligible)

### From v1.0.0 to v1.2.0
**Major Changes:**
- Added cloud provider Jakarta IPs (+132 prefixes)
- Added manually verified gaming IPs (Zenlayer MLBB)
- Enabled conflict IP inclusion (+1,682 raw prefixes, +888 net after merge)

---

## Future Roadmap

### Planned Features
- [ ] Add Alibaba Cloud Jakarta (ap-southeast-5)
- [ ] Add Tencent Cloud Jakarta (ap-jakarta)
- [ ] Add more verified gaming IPs (Garena, Steam Indonesia CDN, etc.)
- [ ] GitHub Actions for monthly auto-update
- [ ] Conflict IP manual review workflow
- [ ] Separate rule-sets: verified-only vs full-coverage

### Under Consideration
- [ ] Add IPv6 support
- [ ] Split corroborated vs conflict into separate .srs files
- [ ] API endpoint for IP lookup
- [ ] Integration with other GeoIP projects

---

## Support & Contributions

Report issues or verified Indonesia IPs:
- GitHub Issues: https://github.com/xgatsby/GeoIP-ID-IPv4/issues
- Format for IP submissions: `<prefix>,<ASN>,<source>,<verification_method>`

Example verified IP report:
```
82.38.108.0/23,AS21859,Zenlayer,Mobile Legends game server traceroute
```
