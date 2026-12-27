# GeoSite Indonesia - Data Sources & Implementation Plan

## Target
Build comprehensive **geosite-id.srs** for sing-box with high-quality Indonesia domains (Desember 2026+)

---

## 1. OFFICIAL REGISTRY (Highest Quality)

### PANDI (.id Registry)
- **URL:** https://pandi.id
- **Coverage:** All registered .id domains
  - `co.id` - Commercial
  - `ac.id` - Academic
  - `go.id` - Government
  - `sch.id` - School
  - `web.id` - Personal/Web
  - `or.id` - Organization
- **Access:**
  - WHOIS bulk query (if available)
  - Public zone file (need registrar access)
  - Scrape PANDI website directory
- **Estimated:** 500,000+ .id domains
- **Quality:** ⭐⭐⭐⭐⭐ (Official registry)
- **Update:** Real-time (registry data)

---

## 2. COMMUNITY LISTS (Partial Coverage)

### v2fly/domain-list-community
- **Repo:** https://github.com/v2fly/domain-list-community
- **Indonesia Files:**
  - `data/category-games-id` - Mobile Legends, Free Fire, PUBG Mobile, Garena, Moonton
  - `data/google-id` - Google services Indonesia domains
  - `data/apple-id` - Apple services Indonesia domains
  - (Check if more categories exist: news-id, ecommerce-id, streaming-id)
- **Format:** Plaintext, one domain per line
- **Quality:** ⭐⭐⭐ (Community-maintained, CN-focused)
- **Update:** Community contributions (irregular)

### Download Command:
```bash
# Clone v2fly domain-list
git clone https://github.com/v2fly/domain-list-community.git
cd domain-list-community/data

# Extract Indonesia categories
grep -l "id" * | grep -i category
```

---

## 3. POPULARITY RANKINGS (Top Sites)

### Tranco List (Indonesia Filter)
- **URL:** https://tranco-list.eu
- **API:** https://tranco-list.eu/download/XXXXX/1000000
- **Filter:** Top 10,000 domains → filter by:
  - `.id` ccTLD
  - Known Indonesia domains (.com with Indonesia business)
  - ASN Indonesia hosting
- **Quality:** ⭐⭐⭐⭐ (Empirical web traffic data)
- **Update:** Daily rankings

### SimilarWeb Indonesia Top Sites
- **Source:** https://www.similarweb.com/top-websites/indonesia/
- **Coverage:** Top 50-100 most visited sites in Indonesia
- **Categories:** News, E-commerce, Social, Entertainment, Banking
- **Quality:** ⭐⭐⭐⭐ (Commercial analytics)
- **Update:** Monthly

---

## 4. CATEGORY-SPECIFIC SOURCES

### A. E-Commerce Indonesia
```
# Major platforms
tokopedia.com
shopee.co.id
bukalapak.com
lazada.co.id
blibli.com
jd.id
orami.co.id
zalora.co.id
bhinneka.com
```

### B. Banking & Finance
```
# Banks
bca.co.id
mandiri.co.id
bni.co.id
bri.co.id
cimb.co.id
danamon.co.id
permatabank.com
btn.co.id

# Fintech
ovo.id
gopay.co.id
dana.id
linkaja.id
shopeepay.co.id
```

### C. Government (.go.id)
```
# National
indonesia.go.id
kemenkeu.go.id
kemendagri.go.id
kemenag.go.id
kemenlu.go.id

# Regional
jakarta.go.id
bandung.go.id
surabaya.go.id
```

### D. News & Media
```
# Major news portals
kompas.com
detik.com
tribunnews.com
liputan6.com
cnnindonesia.com
tempo.co
okezone.com
sindonews.com
antaranews.com
```

### E. Gaming & Entertainment
```
# Gaming platforms
garena.co.id
mobilelegends.com
ff.garena.com
pubgmobile.com
genshin.hoyoverse.com (Indonesia servers)
codm.garena.com

# Streaming
vidio.com
goplay.co.id
wetv.vip (Indonesia content)
iqiyi.com (Indonesia)
viu.com
```

### F. Telco & ISP
```
# Operators
telkomsel.com
indosat.com
xl.co.id
tri.co.id
smartfren.com

# ISP portals
indihome.co.id
biznet.co.id
myrepublic.co.id
```

### G. Education (.ac.id)
```
# Top universities
ui.ac.id
itb.ac.id
ugm.ac.id
its.ac.id
unpad.ac.id
undip.ac.id
```

---

## 5. TECHNICAL SOURCES

### Common Crawl + ccTLD Filter
- **URL:** https://commoncrawl.org
- **Method:** Download crawl index → extract .id domains
- **Coverage:** Millions of .id domains (including dead/parked)
- **Quality:** ⭐⭐⭐ (Needs cleaning - many low-quality domains)
- **Size:** Very large (TB-scale data)

### Certificate Transparency Logs
- **Source:** https://crt.sh
- **Query:** `%.id` to find all .id SSL certificates
- **Coverage:** Active HTTPS sites only
- **Quality:** ⭐⭐⭐⭐ (Active domains with valid certs)
- **API:** https://crt.sh/?q=%.id&output=json

---

## 6. EXISTING GEOSITE PROJECTS (For Reference)

### Loyalsoldier/v2ray-rules-dat
- **Repo:** https://github.com/Loyalsoldier/v2ray-rules-dat
- **Indonesia:** Check if `geosite:id` or `geosite:indonesia` exists
- **Format:** .dat (V2Ray format, convertible to sing-box)

### MetaCubeX/meta-rules-dat
- **Repo:** https://github.com/MetaCubeX/meta-rules-dat
- **Check:** Indonesia categories

---

## 🛠️ IMPLEMENTATION STRATEGY

### Phase 1: Collect Data (MVP)
1. **Scrape v2fly categories** → ~500-1000 domains
2. **Manual curated list** → Top 200 Indonesia sites (banking, gov, news, ecommerce)
3. **Merge & deduplicate** → ~1,500 high-quality domains
4. **Output:** `geosite-id-core.srs` (small, high-confidence)

### Phase 2: Expand Coverage
1. **Tranco Top 10K** → Filter .id ccTLD → +5,000 domains
2. **PANDI .id registry** → Scrape/API → +50,000 domains
3. **Certificate Transparency** → Active .id domains → +20,000 domains
4. **Quality filter:** Remove parked/dead domains
5. **Output:** `geosite-id-full.srs` (comprehensive)

### Phase 3: Categorization
1. Split by category:
   - `geosite-id-ecommerce.srs`
   - `geosite-id-banking.srs`
   - `geosite-id-games.srs`
   - `geosite-id-news.srs`
   - `geosite-id-gov.srs`
   - `geosite-id-streaming.srs`
2. Users can route different categories differently

---

## 📊 ESTIMATED COVERAGE

| Source | Domains | Quality | Effort |
|--------|---------|---------|--------|
| v2fly community | 500-1,000 | ⭐⭐⭐ | Low (download) |
| Manual curated | 200-500 | ⭐⭐⭐⭐⭐ | Medium (research) |
| Tranco .id filter | 5,000-10,000 | ⭐⭐⭐⭐ | Low (API) |
| PANDI registry | 50,000-500,000 | ⭐⭐⭐⭐⭐ | High (scraping) |
| Cert Transparency | 10,000-50,000 | ⭐⭐⭐⭐ | Medium (API) |
| Common Crawl | 500,000+ | ⭐⭐ | Very High (filtering) |

**Realistic Target (MVP):** 10,000-20,000 high-quality Indonesia domains

---

## 🚀 QUICK START (MVP)

### Step 1: Clone v2fly domain-list
```bash
git clone https://github.com/v2fly/domain-list-community.git
cd domain-list-community/data
ls -la | grep -i id
```

### Step 2: Check SagerNet sing-geosite releases
```bash
# Download latest geosite.db
wget https://github.com/SagerNet/sing-geosite/releases/latest/download/geosite.db

# Check if Indonesia categories exist
sing-box geosite list geosite.db | grep -i id
```

### Step 3: Manual curated list (start small)
Create `indonesia-core.txt` with top 200 essential domains.

### Step 4: Build sing-box ruleset
```bash
# Convert to sing-box format
sing-box rule-set compile --type domain --output geosite-id.srs indonesia-core.txt
```

---

## 📝 NEXT STEPS FOR THIS PROJECT

1. **Should we add geosite pipeline to this project?**
   - Similar architecture to geoip-id pipeline
   - `cmd/geosite-id/` for domain processing
   - `config/geosite-sources.yaml` for domain sources

2. **Or create separate project?**
   - `geosite-id-domain` repository
   - Keeps geoip-id focused on IP ranges
   - Cross-reference between projects

3. **Implementation effort:**
   - MVP (manual curated): 1-2 days
   - Full pipeline (automated sources): 1-2 weeks
   - Maintenance: Weekly updates needed

---

## 🔗 USEFUL LINKS

- v2fly domain-list: https://github.com/v2fly/domain-list-community
- SagerNet sing-geosite: https://github.com/SagerNet/sing-geosite
- Tranco List: https://tranco-list.eu
- PANDI: https://pandi.id
- Certificate Transparency: https://crt.sh
- sing-box docs: https://sing-box.sagernet.org/configuration/rule-set/

---

**Last Updated:** 2026-12-27
**Status:** Research & Planning Phase
