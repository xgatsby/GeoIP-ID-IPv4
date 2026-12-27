# Raw Links untuk sing-box Rule-Set

## 🔗 GitHub Releases (Recommended)

### GeoIP Indonesia
```
https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geoip-id-ipv4.srs
```

### GeoSite Indonesia
```
https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geosite-indonesia.srs
```

---

## 📦 Alternative Links

### Option 1: GitHub Releases (Latest - Auto-update)
**Recommended** - Selalu download versi terbaru

- **GeoIP:** `https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geoip-id-ipv4.srs`
- **GeoSite:** `https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geosite-indonesia.srs`

**Keuntungan:**
- ✅ Selalu versi terbaru
- ✅ Stable release only
- ✅ Tidak ada cache issue

---

### Option 2: GitHub Releases (Specific Version)
Lock ke versi tertentu (v1.3.2)

- **GeoIP:** `https://github.com/xgatsby/GeoIP-ID-IPv4/releases/download/v1.3.2/geoip-id-ipv4.srs`
- **GeoSite:** `https://github.com/xgatsby/GeoIP-ID-IPv4/releases/download/v1.3.2/geosite-indonesia.srs`

**Keuntungan:**
- ✅ Versi terkunci (predictable)
- ✅ Tidak update otomatis

---

### Option 3: GitHub Raw (Branch main)
Langsung dari repository branch main

- **GeoIP:** `https://raw.githubusercontent.com/xgatsby/GeoIP-ID-IPv4/main/output/sing-box/geoip-id-ipv4.srs`
- **GeoSite:** `https://raw.githubusercontent.com/xgatsby/GeoIP-ID-IPv4/main/output/sing-box/geosite-indonesia.srs`

**Keuntungan:**
- ✅ Langsung dari repo
- ⚠️ Bisa unstable (development changes)

---

### Option 4: jsDelivr CDN (Fastest)
Via CDN untuk download lebih cepat

- **GeoIP:** `https://cdn.jsdelivr.net/gh/xgatsby/GeoIP-ID-IPv4@main/output/sing-box/geoip-id-ipv4.srs`
- **GeoSite:** `https://cdn.jsdelivr.net/gh/xgatsby/GeoIP-ID-IPv4@main/output/sing-box/geosite-indonesia.srs`

**Keuntungan:**
- ✅ Lebih cepat (CDN global)
- ✅ Cache di edge servers
- ⚠️ Cache delay (update bisa delay 24 jam)

**Lock ke version:**
- **GeoIP:** `https://cdn.jsdelivr.net/gh/xgatsby/GeoIP-ID-IPv4@v1.3.2/output/sing-box/geoip-id-ipv4.srs`
- **GeoSite:** `https://cdn.jsdelivr.net/gh/xgatsby/GeoIP-ID-IPv4@v1.3.2/output/sing-box/geosite-indonesia.srs`

---

## 🚀 Cara Pakai di sing-box

### 1. Remote Rule-Set (Auto-update)

```json
{
  "route": {
    "rules": [
      {
        "rule_set": ["geosite-indonesia", "geoip-indonesia"],
        "outbound": "direct"
      }
    ],
    "rule_set": [
      {
        "type": "remote",
        "tag": "geosite-indonesia",
        "format": "binary",
        "url": "https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geosite-indonesia.srs",
        "download_detour": "direct",
        "update_interval": "7d"
      },
      {
        "type": "remote",
        "tag": "geoip-indonesia",
        "format": "binary",
        "url": "https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geoip-id-ipv4.srs",
        "download_detour": "direct",
        "update_interval": "7d"
      }
    ]
  }
}
```

### 2. Local Rule-Set (Manual update)

**Download files:**
```bash
# Windows PowerShell
Invoke-WebRequest -Uri "https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geoip-id-ipv4.srs" -OutFile "geoip-id-ipv4.srs"
Invoke-WebRequest -Uri "https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geosite-indonesia.srs" -OutFile "geosite-indonesia.srs"

# Linux/macOS
wget https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geoip-id-ipv4.srs
wget https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geosite-indonesia.srs
```

**Config:**
```json
{
  "route": {
    "rules": [
      {
        "rule_set": ["geosite-indonesia", "geoip-indonesia"],
        "outbound": "direct"
      }
    ],
    "rule_set": [
      {
        "type": "local",
        "tag": "geosite-indonesia",
        "format": "binary",
        "path": "./geosite-indonesia.srs"
      },
      {
        "type": "local",
        "tag": "geoip-indonesia",
        "format": "binary",
        "path": "./geoip-id-ipv4.srs"
      }
    ]
  }
}
```

---

## 📝 Notes

### Update Interval
- `1d` - Daily update (frequent)
- `7d` - Weekly update (recommended)
- `30d` - Monthly update (conservative)

### Download Detour
- `direct` - Download langsung tanpa proxy
- `proxy` - Download via proxy (jika GitHub di-block)

### Cache Behavior
- **GitHub Releases:** No CDN cache, langsung dari server
- **GitHub Raw:** Cache 5 menit
- **jsDelivr CDN:** Cache 1 hari, bisa force refresh dengan `?v=timestamp`

---

## 🎯 Recommendation

**Production Use:**
```json
{
  "url": "https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geosite-indonesia.srs",
  "update_interval": "7d"
}
```

**Development/Testing:**
```json
{
  "url": "https://raw.githubusercontent.com/xgatsby/GeoIP-ID-IPv4/main/output/sing-box/geosite-indonesia.srs",
  "update_interval": "1d"
}
```

**Fastest (CDN):**
```json
{
  "url": "https://cdn.jsdelivr.net/gh/xgatsby/GeoIP-ID-IPv4@main/output/sing-box/geosite-indonesia.srs",
  "update_interval": "7d"
}
```

---

## 🔄 Verify Links

Test download:
```bash
# Check if link works
curl -I https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geoip-id-ipv4.srs

# Download and check size
curl -sL https://github.com/xgatsby/GeoIP-ID-IPv4/releases/latest/download/geoip-id-ipv4.srs | wc -c
```

Expected sizes:
- `geoip-id-ipv4.srs` - ~37 KB
- `geosite-indonesia.srs` - ~1.4 KB

---

**Last Updated:** 2026-12-27  
**Version:** v1.3.2
