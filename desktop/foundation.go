package main

// Foundation v1.0.0: Google login (OAuth 2.0 PKCE, loopback), Google Drive
// sync into the offline folders, ECDSA-signed licensing, OCR queue/runner.
// No secrets are hardcoded: the Google client ID is entered by the owner in
// config.json (or the /account page) and tokens stay in data/.session.json
// on this computer only. The license private key never ships in the app;
// only the public key below is embedded.

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const LICENSE_PUB_B64 = "MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEbunklMEfbuwH/fuKFyUgeRgD57TZnqaSvoyXpWJ4sXNPeHC9WJw3O2oAtVAFtcVbis6f/vXE0w+eOaJLYRAxLQ=="
const TRIAL_DAYS = 14

type cfg struct {
	GoogleClientID     string `json:"google_client_id"`
	GoogleClientSecret string `json:"google_client_secret,omitempty"`
	DriveFolderID      string `json:"drive_folder_id,omitempty"`
}
type session struct {
	Email   string `json:"email"`
	Name    string `json:"name"`
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token,omitempty"`
	Expiry  int64  `json:"expiry"`
}
type lic struct {
	Key    string `json:"key"`
	Email  string `json:"email"`
	Plan   string `json:"plan"`
	Expiry int64  `json:"expiry"`
}

var pkceVerifier, oauthState string

func loadCfg() cfg {
	var c cfg
	b, _ := os.ReadFile(filepath.Join(base, "config.json"))
	json.Unmarshal(b, &c)
	return c
}
func saveJSON(p string, v interface{}) {
	b, _ := json.MarshalIndent(v, "", " ")
	os.MkdirAll(filepath.Dir(p), 0755)
	os.WriteFile(p, b, 0600)
}
func loadSession() session {
	var s session
	b, _ := os.ReadFile(filepath.Join(base, "data", ".session.json"))
	json.Unmarshal(b, &s)
	return s
}
func loadLic() lic {
	var l lic
	b, _ := os.ReadFile(filepath.Join(base, "data", ".license.json"))
	json.Unmarshal(b, &l)
	return l
}
func trialLeft() int {
	p := filepath.Join(base, "data", ".first_run")
	b, err := os.ReadFile(p)
	if err != nil {
		os.MkdirAll(filepath.Dir(p), 0755)
		os.WriteFile(p, []byte(strconv.FormatInt(time.Now().Unix(), 10)), 0644)
		return TRIAL_DAYS
	}
	t0, _ := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	left := TRIAL_DAYS - int(time.Since(time.Unix(t0, 0)).Hours()/24)
	if left < 0 {
		left = 0
	}
	return left
}

// License key format: base64url(payload) "." base64url(ECDSA-SHA256 sig)
// payload = email|plan|expiryUnix|deviceOrStar
func verifyLicense(key string) (lic, bool) {
	parts := strings.Split(strings.TrimSpace(key), ".")
	if len(parts) != 2 {
		return lic{}, false
	}
	payload, err1 := base64.RawURLEncoding.DecodeString(parts[0])
	sig, err2 := base64.RawURLEncoding.DecodeString(parts[1])
	pubB, _ := base64.StdEncoding.DecodeString(LICENSE_PUB_B64)
	pubAny, err3 := x509.ParsePKIXPublicKey(pubB)
	if err1 != nil || err2 != nil || err3 != nil {
		return lic{}, false
	}
	h := sha256.Sum256(payload)
	if !ecdsa.VerifyASN1(pubAny.(*ecdsa.PublicKey), h[:], sig) {
		return lic{}, false
	}
	f := strings.Split(string(payload), "|")
	if len(f) < 3 {
		return lic{}, false
	}
	exp, _ := strconv.ParseInt(f[2], 10, 64)
	return lic{Key: key, Email: f[0], Plan: f[1], Expiry: exp}, true
}
func licenseStatus() map[string]interface{} {
	l := loadLic()
	if l.Key != "" {
		if _, ok := verifyLicense(l.Key); ok && time.Now().Unix() < l.Expiry {
			return map[string]interface{}{"state": "active", "email": l.Email, "plan": l.Plan,
				"expiry": time.Unix(l.Expiry, 0).Format("2006-01-02")}
		}
		return map[string]interface{}{"state": "expired", "email": l.Email, "plan": l.Plan}
	}
	left := trialLeft()
	state := "trial"
	if left == 0 {
		state = "trial_expired"
	}
	return map[string]interface{}{"state": state, "trial_days_left": left}
}

func accessToken() (string, error) {
	s := loadSession()
	if s.Access == "" {
		return "", fmt.Errorf("not_logged_in")
	}
	if time.Now().Unix() < s.Expiry-60 {
		return s.Access, nil
	}
	if s.Refresh == "" {
		return "", fmt.Errorf("session_expired_login_again")
	}
	c := loadCfg()
	form := url.Values{"client_id": {c.GoogleClientID}, "client_secret": {c.GoogleClientSecret},
		"refresh_token": {s.Refresh}, "grant_type": {"refresh_token"}}
	resp, err := http.PostForm("https://oauth2.googleapis.com/token", form)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var j struct {
		Access string `json:"access_token"`
		Exp    int64  `json:"expires_in"`
	}
	json.NewDecoder(resp.Body).Decode(&j)
	if j.Access == "" {
		return "", fmt.Errorf("refresh_failed")
	}
	s.Access, s.Expiry = j.Access, time.Now().Unix()+j.Exp
	saveJSON(filepath.Join(base, "data", ".session.json"), s)
	return s.Access, nil
}

func ocrQueue() []string {
	var out []string
	mu.Lock()
	defer mu.Unlock()
	for _, d := range docs {
		low := strings.ToLower(d.Name)
		if strings.HasSuffix(low, ".pdf") && len(strings.TrimSpace(d.Text)) < 20 {
			out = append(out, d.Path)
		}
	}
	// images dropped in data folders also queue for OCR
	for _, cat := range []string{"male", "female", "general"} {
		ents, _ := os.ReadDir(filepath.Join(base, "data", cat))
		for _, e := range ents {
			n := strings.ToLower(e.Name())
			if strings.HasSuffix(n, ".png") || strings.HasSuffix(n, ".jpg") || strings.HasSuffix(n, ".jpeg") {
				out = append(out, filepath.Join(base, "data", cat, e.Name()))
			}
		}
	}
	return out
}

func runOCR(path string) (string, error) {
	if _, err := exec.LookPath("tesseract"); err != nil {
		return "", fmt.Errorf("tesseract_not_installed_see_OCR_md")
	}
	tmp, _ := os.MkdirTemp("", "dcds-ocr")
	defer os.RemoveAll(tmp)
	var imgs []string
	if strings.HasSuffix(strings.ToLower(path), ".pdf") {
		if _, err := exec.LookPath("pdftoppm"); err != nil {
			return "", fmt.Errorf("pdftoppm_not_installed_see_OCR_md")
		}
		exec.Command("pdftoppm", "-png", "-r", "200", "-f", "1", "-l", "20", path, filepath.Join(tmp, "p")).Run()
		ents, _ := os.ReadDir(tmp)
		for _, e := range ents {
			imgs = append(imgs, filepath.Join(tmp, e.Name()))
		}
	} else {
		imgs = []string{path}
	}
	var sb strings.Builder
	for _, im := range imgs {
		out, err := exec.Command("tesseract", im, "stdout", "-l", "ben+eng").Output()
		if err != nil {
			out, err = exec.Command("tesseract", im, "stdout", "-l", "eng").Output()
			if err != nil {
				return "", err
			}
		}
		sb.Write(out)
		sb.WriteString("\n")
	}
	dst := filepath.Join(filepath.Dir(path), "ocr_"+strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))+".txt")
	os.WriteFile(dst, []byte(sb.String()), 0644)
	return dst, nil
}

const accountPage = `<!doctype html><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>অ্যাকাউন্ট • Digital Center Data Search</title>
<style>body{font-family:"Hind Siliguri","Segoe UI",system-ui,sans-serif;margin:0;color:#fff;min-height:100vh;background:linear-gradient(135deg,#03170f,#0f3b2c 55%,#03170f)}
main{max-width:860px;margin:auto;padding:28px 18px 60px}.glass{background:rgba(255,255,255,.10);backdrop-filter:blur(18px);border:1px solid rgba(255,255,255,.22);border-radius:24px;padding:22px;margin:16px 0}
button{font:inherit;color:#fff;border:1px solid rgba(255,255,255,.25);background:rgba(255,255,255,.10);padding:10px 18px;border-radius:999px;cursor:pointer}
.primary{background:linear-gradient(135deg,#10b981,#0d9488);border-color:transparent;font-weight:700}
input,select,textarea{width:100%;font:inherit;color:#fff;background:rgba(255,255,255,.12);border:1px solid rgba(255,255,255,.3);border-radius:14px;padding:12px;margin:6px 0 14px;box-sizing:border-box}
option{color:#111}small{opacity:.7}a{color:#6ee7b7}</style><main>
<h1>🗄️🔍 অ্যাকাউন্ট ও ভিত্তি (v1.0.0)</h1><p><a href="/">← অনুসন্ধানে ফিরুন</a></p><div id=st></div>
<div class=glass><h2>1) Google Login সেটআপ</h2>
<p><small>Google Cloud Console → APIs &amp; Services → Credentials → OAuth client ID (Desktop app) বানিয়ে Client ID এখানে বসান। Drive API চালু করুন। বিস্তারিত SETUP.md-তে।</small></p>
<label>Google Client ID<input id=cid placeholder="xxxx.apps.googleusercontent.com"></label>
<label>Client Secret (Desktop client-এর, লোকালেই থাকে)<input id=csec type=password></label>
<label>Drive Folder ID (ঐচ্ছিক)<input id=folder></label>
<button class=primary onclick=saveCfg()>সেভ করুন</button> <a href="/auth/google/start"><button>Google দিয়ে লগইন করুন</button></a>
<button onclick=logout()>লগআউট</button><p id=authMsg></p></div>
<div class=glass><h2>2) Google Drive Sync</h2>
<p><small>Drive-এর PDF/CSV/JSON/TXT ডাউনলোড হয়ে অফলাইন ফোল্ডারে স্থায়ী থাকে, তারপর অফলাইনে খোঁজা যায়। একই ফাইল আবার ডাউনলোড হয় না।</small></p>
<label>বিভাগ<select id=cat><option value=male>পুরুষ (male)</option><option value=female>মহিলা (female)</option><option value=general selected>সাধারণ / দলিল</option></select></label>
<button class=primary onclick=syncDrive()>Drive থেকে Sync করুন</button><p id=driveMsg></p></div>
<div class=glass><h2>3) লাইসেন্স</h2><p id=licMsg></p>
<label>লাইসেন্স কী<textarea id=key rows=3 placeholder="Digital Centre Tools থেকে পাওয়া কী বসান"></textarea></label>
<button class=primary onclick=activate()>সক্রিয় করুন</button></div>
<div class=glass><h2>4) OCR (স্ক্যান PDF)</h2><p id=ocrMsg></p>
<button class=primary onclick=runOcr()>OCR চালান (বাংলা+ইংরেজি)</button>
<p><small>টেক্সট-ছাড়া স্ক্যান PDF ও ছবি queue-তে আসে। Tesseract লাগে — OCR.md দেখুন।</small></p></div>
</main><script>
const $=id=>document.getElementById(id);
async function load(){const d=await(await fetch('/api/foundation/status')).json();
 $('st').innerHTML='<div class=glass><b>সংস্করণ v'+d.version+'</b> • Google: '+(d.google.email?('✓ '+d.google.email):(d.google.configured?'লগইন করা নেই':'Client ID বসানো নেই'))+
 ' • লাইসেন্স: '+d.license.state+(d.license.trial_days_left!==undefined?' ('+d.license.trial_days_left+' দিন বাকি)':'')+' • OCR queue: '+d.ocr_queue+'</div>';
 $('licMsg').textContent='অবস্থা: '+d.license.state+(d.license.email?' • '+d.license.email:'')+(d.license.expiry?' • মেয়াদ '+d.license.expiry:'');
 $('ocrMsg').textContent=d.ocr_queue+'টি ফাইল OCR-এর অপেক্ষায়';}
async function saveCfg(){const r=await(await fetch('/api/config',{method:'POST',headers:{'Content-Type':'application/json'},
 body:JSON.stringify({google_client_id:$('cid').value.trim(),google_client_secret:$('csec').value.trim(),drive_folder_id:$('folder').value.trim()})})).json();
 $('authMsg').textContent=r.ok?'সেভ হয়েছে ✓ এখন Google দিয়ে লগইন করুন':'সেভ হয়নি';load()}
async function logout(){await fetch('/auth/logout',{method:'POST'});load()}
async function syncDrive(){$('driveMsg').textContent='Sync চলছে…';
 const r=await(await fetch('/api/drive/sync?cat='+$('cat').value,{method:'POST'})).json();
 $('driveMsg').textContent=r.error?('হয়নি: '+r.error):('হয়ে গেছে ✓ নতুন '+r.downloaded+'টি, আগেই ছিল '+r.skipped+'টি');load()}
async function activate(){const r=await(await fetch('/api/license/activate',{method:'POST',headers:{'Content-Type':'application/json'},
 body:JSON.stringify({key:$('key').value.trim()})})).json();
 $('licMsg').textContent=r.ok?'লাইসেন্স সক্রিয় ✓':'কী সঠিক নয় বা মেয়াদ শেষ';load()}
async function runOcr(){$('ocrMsg').textContent='OCR চলছে…';
 const r=await(await fetch('/api/ocr/run',{method:'POST'})).json();
 $('ocrMsg').textContent=r.error?('হয়নি: '+r.error):('হয়ে গেছে ✓ '+r.done+'টি ফাইল');load()}
load();
</script>`

func registerFoundation() {
	http.HandleFunc("/account", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html;charset=utf-8")
		io.WriteString(w, accountPage)
	})
	http.HandleFunc("/api/foundation/status", func(w http.ResponseWriter, r *http.Request) {
		c, s := loadCfg(), loadSession()
		jsonW(w, map[string]interface{}{"version": VERSION,
			"google":  map[string]interface{}{"configured": c.GoogleClientID != "", "email": s.Email, "name": s.Name},
			"license": licenseStatus(), "ocr_queue": len(ocrQueue())})
	})
	http.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		var c cfg
		json.NewDecoder(r.Body).Decode(&c)
		old := loadCfg()
		if c.GoogleClientSecret == "" {
			c.GoogleClientSecret = old.GoogleClientSecret
		}
		saveJSON(filepath.Join(base, "config.json"), c)
		jsonW(w, map[string]bool{"ok": true})
	})
	http.HandleFunc("/auth/google/start", func(w http.ResponseWriter, r *http.Request) {
		c := loadCfg()
		if c.GoogleClientID == "" {
			http.Redirect(w, r, "/account", 302)
			return
		}
		vb := make([]byte, 32)
		rand.Read(vb)
		pkceVerifier = base64.RawURLEncoding.EncodeToString(vb)
		h := sha256.Sum256([]byte(pkceVerifier))
		sb := make([]byte, 16)
		rand.Read(sb)
		oauthState = base64.RawURLEncoding.EncodeToString(sb)
		q := url.Values{"client_id": {c.GoogleClientID},
			"redirect_uri":          {"http://" + r.Host + "/auth/callback"},
			"response_type":         {"code"},
			"scope":                 {"openid email profile https://www.googleapis.com/auth/drive.readonly"},
			"code_challenge":        {base64.RawURLEncoding.EncodeToString(h[:])},
			"code_challenge_method": {"S256"}, "state": {oauthState},
			"access_type": {"offline"}, "prompt": {"consent"}}
		http.Redirect(w, r, "https://accounts.google.com/o/oauth2/v2/auth?"+q.Encode(), 302)
	})
	http.HandleFunc("/auth/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != oauthState || r.URL.Query().Get("code") == "" {
			http.Error(w, "login failed", 400)
			return
		}
		c := loadCfg()
		form := url.Values{"client_id": {c.GoogleClientID}, "client_secret": {c.GoogleClientSecret},
			"code": {r.URL.Query().Get("code")}, "code_verifier": {pkceVerifier},
			"grant_type": {"authorization_code"}, "redirect_uri": {"http://" + r.Host + "/auth/callback"}}
		resp, err := http.PostForm("https://oauth2.googleapis.com/token", form)
		if err != nil {
			http.Error(w, "token exchange failed", 502)
			return
		}
		defer resp.Body.Close()
		var tok struct {
			Access  string `json:"access_token"`
			Refresh string `json:"refresh_token"`
			Exp     int64  `json:"expires_in"`
		}
		json.NewDecoder(resp.Body).Decode(&tok)
		if tok.Access == "" {
			http.Error(w, "no access token (client id/secret check করুন)", 502)
			return
		}
		req, _ := http.NewRequest("GET", "https://openidconnect.googleapis.com/v1/userinfo", nil)
		req.Header.Set("Authorization", "Bearer "+tok.Access)
		ur, _ := http.DefaultClient.Do(req)
		var ui struct{ Email, Name string }
		if ur != nil {
			json.NewDecoder(ur.Body).Decode(&ui)
			ur.Body.Close()
		}
		saveJSON(filepath.Join(base, "data", ".session.json"),
			session{ui.Email, ui.Name, tok.Access, tok.Refresh, time.Now().Unix() + tok.Exp})
		http.Redirect(w, r, "/account", 302)
	})
	http.HandleFunc("/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		os.Remove(filepath.Join(base, "data", ".session.json"))
		jsonW(w, map[string]bool{"ok": true})
	})
	http.HandleFunc("/api/drive/sync", func(w http.ResponseWriter, r *http.Request) {
		tok, err := accessToken()
		if err != nil {
			jsonW(w, map[string]string{"error": err.Error()})
			return
		}
		cat := r.URL.Query().Get("cat")
		if cat != "male" && cat != "female" {
			cat = "general"
		}
		c := loadCfg()
		query := "trashed=false and (mimeType='application/pdf' or mimeType='text/csv' or mimeType='application/json' or mimeType='text/plain')"
		if c.DriveFolderID != "" {
			query = "'" + c.DriveFolderID + "' in parents and " + query
		}
		downloaded, skipped := 0, 0
		pageToken := ""
		for {
			q := url.Values{"q": {query}, "fields": {"nextPageToken,files(id,name,size,mimeType)"}, "pageSize": {"100"}}
			if pageToken != "" {
				q.Set("pageToken", pageToken)
			}
			req, _ := http.NewRequest("GET", "https://www.googleapis.com/drive/v3/files?"+q.Encode(), nil)
			req.Header.Set("Authorization", "Bearer "+tok)
			resp, err := http.DefaultClient.Do(req)
			if err != nil || resp.StatusCode != 200 {
				jsonW(w, map[string]string{"error": "drive_list_failed"})
				return
			}
			var j struct {
				Next  string `json:"nextPageToken"`
				Files []struct {
					ID, Name, Size string
				} `json:"files"`
			}
			json.NewDecoder(resp.Body).Decode(&j)
			resp.Body.Close()
			for _, f := range j.Files {
				dst := filepath.Join(base, "data", cat, filepath.Base(f.Name))
				if st, err := os.Stat(dst); err == nil && strconv.FormatInt(st.Size(), 10) == f.Size {
					skipped++
					continue
				}
				dreq, _ := http.NewRequest("GET", "https://www.googleapis.com/drive/v3/files/"+f.ID+"?alt=media", nil)
				dreq.Header.Set("Authorization", "Bearer "+tok)
				dresp, err := http.DefaultClient.Do(dreq)
				if err != nil || dresp.StatusCode != 200 {
					continue
				}
				out, _ := os.Create(dst)
				io.Copy(out, dresp.Body)
				out.Close()
				dresp.Body.Close()
				downloaded++
			}
			if j.Next == "" {
				break
			}
			pageToken = j.Next
		}
		scan()
		jsonW(w, map[string]int{"downloaded": downloaded, "skipped": skipped})
	})
	http.HandleFunc("/api/license/activate", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Key string }
		json.NewDecoder(r.Body).Decode(&in)
		l, ok := verifyLicense(in.Key)
		if !ok || time.Now().Unix() >= l.Expiry {
			jsonW(w, map[string]bool{"ok": false})
			return
		}
		saveJSON(filepath.Join(base, "data", ".license.json"), l)
		jsonW(w, map[string]interface{}{"ok": true, "license": licenseStatus()})
	})
	http.HandleFunc("/api/license/status", func(w http.ResponseWriter, r *http.Request) {
		jsonW(w, licenseStatus())
	})
	http.HandleFunc("/api/ocr/queue", func(w http.ResponseWriter, r *http.Request) {
		q := ocrQueue()
		if q == nil {
			q = []string{}
		}
		jsonW(w, map[string]interface{}{"queue": q, "count": len(q)})
	})
	http.HandleFunc("/api/ocr/run", func(w http.ResponseWriter, r *http.Request) {
		done := 0
		for _, p := range ocrQueue() {
			if _, err := runOCR(p); err != nil {
				jsonW(w, map[string]interface{}{"error": err.Error(), "done": done})
				return
			}
			done++
		}
		scan()
		jsonW(w, map[string]int{"done": done})
	})
}
