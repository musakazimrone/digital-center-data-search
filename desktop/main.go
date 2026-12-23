package main

import (
	"bytes"
	"compress/zlib"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const VERSION = "1.0.0"
const UPDATE_API = "https://api.github.com/repos/musakazimroni/digital-center-data-search/releases/latest"

type Doc struct {
	Path, Cat, Name, Text, Low string
	Size, Mod                  int64
	Pages, Records             int
}

var mu sync.Mutex
var docs []Doc
var base string

func norm(s string) string {
	r := strings.NewReplacer("০", "0", "১", "1", "২", "2", "৩", "3", "৪", "4", "৫", "5", "৬", "6", "৭", "7", "৮", "8", "৯", "9")
	return strings.ToLower(r.Replace(s))
}
func pdfText(b []byte) string {
	var out strings.Builder
	re := regexp.MustCompile(`(?s)stream\r?\n(.*?)endstream`)
	for _, m := range re.FindAllSubmatch(b, -1) {
		data := m[1]
		if z, err := zlib.NewReader(bytes.NewReader(data)); err == nil {
			d, _ := io.ReadAll(z)
			z.Close()
			data = d
		}
		s := string(data)
		// literal strings in Tj/TJ
		for _, sm := range regexp.MustCompile(`\((?:\\.|[^\\()])*\)`).FindAllString(s, -1) {
			t := sm[1 : len(sm)-1]
			t = strings.ReplaceAll(t, `\(`, "(")
			t = strings.ReplaceAll(t, `\)`, ")")
			t = strings.ReplaceAll(t, `\\`, `\`)
			out.WriteString(t)
			out.WriteString(" ")
		}
		out.WriteString("\n")
	}
	if out.Len() < 20 { // fallback printable
		for _, c := range string(b) {
			if c > 31 && c < 127 || c > 127 {
				out.WriteRune(c)
			}
		}
	}
	return out.String()
}

func extract(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	if strings.HasSuffix(strings.ToLower(p), ".pdf") {
		return pdfText(b)
	}
	return string(b)
}
func pagesOf(p string, t string) int {
	if strings.HasSuffix(strings.ToLower(p), ".pdf") {
		b, _ := os.ReadFile(p)
		n := strings.Count(string(b), "/Type /Page") + strings.Count(string(b), "/Type/Page")
		if n > 0 {
			return n
		}
		return max(1, strings.Count(t, "\n"))
	}
	return 1
}
func recordsOf(t string) int {
	n := 0
	for _, l := range strings.Split(t, "\n") {
		if strings.TrimSpace(l) != "" {
			n++
		}
	}
	return n
}
func scan() {
	mu.Lock()
	defer mu.Unlock()
	docs = nil
	for _, cat := range []string{"male", "female", "general"} {
		root := filepath.Join(base, "data", cat)
		os.MkdirAll(root, 0755)
		filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(p))
			if ext != ".pdf" && ext != ".csv" && ext != ".json" && ext != ".txt" {
				return nil
			}
			t := extract(p)
			docs = append(docs, Doc{p, cat, filepath.Base(p), t, norm(filepath.Base(p) + " " + t), info.Size(), info.ModTime().Unix(), pagesOf(p, t), recordsOf(t)})
			return nil
		})
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].Name < docs[j].Name })
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func snippet(t, q string) string {
	low := norm(t)
	i := strings.Index(low, norm(q))
	if i < 0 {
		i = 0
	}
	r := []rune(t)
	ri := len([]rune(t[:min(i, len(t))]))
	return string(r[max(0, ri-80):min(len(r), ri+260)])
}
func lev(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	d := make([][]int, len(ra)+1)
	for i := range d {
		d[i] = make([]int, len(rb)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(ra); i++ {
		for j := 1; j <= len(rb); j++ {
			c := 1
			if ra[i-1] == rb[j-1] {
				c = 0
			}
			d[i][j] = min(min(d[i-1][j]+1, d[i][j-1]+1), d[i-1][j-1]+c)
		}
	}
	return d[len(ra)][len(rb)]
}
func match(low, query, mode string) bool {
	for _, term := range strings.Fields(norm(query)) {
		if mode == "exact" {
			if !regexp.MustCompile(`(^|\s)` + regexp.QuoteMeta(term) + `($|\s|,)`).MatchString(low) {
				return false
			}
		} else if mode == "fuzzy" && !strings.Contains(low, term) {
			ok := false
			for _, w := range strings.FieldsFunc(low, func(r rune) bool { return r == ' ' || r == ',' || r == '\n' }) {
				if lev(w, term) <= max(1, len([]rune(term))/4) {
					ok = true
					break
				}
			}
			if !ok {
				return false
			}
		} else if !strings.Contains(low, term) {
			return false
		}
	}
	return true
}

type Res struct {
	Name, Cat, Path, Snippet string
	Pages, Records           int
	Size                     int64
}

func doSearch(vals map[string]string) []Res {
	mode := vals["mode"]
	cat := vals["cat"]
	var out []Res
	mu.Lock()
	defer mu.Unlock()
	for _, d := range docs {
		if cat != "" && cat != "all" && d.Cat != cat {
			continue
		}
		ok := true
		first := ""
		for _, k := range []string{"q", "name", "father", "mother", "dob", "no", "keyword", "district", "upazila", "union", "village"} {
			v := strings.TrimSpace(vals[k])
			if v == "" {
				continue
			}
			if first == "" {
				first = v
			}
			if !match(d.Low, v, mode) {
				ok = false
				break
			}
		}
		if ok && first != "" {
			out = append(out, Res{d.Name, d.Cat, d.Path, snippet(d.Text, first), d.Pages, d.Records, d.Size})
		}
		if len(out) >= 500 {
			break
		}
	}
	return out
}

const page = `<!doctype html><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>Digital Center Data Search</title>
<link href="https://fonts.googleapis.com/css2?family=Hind+Siliguri:wght@400;500;600;700&display=swap" rel=stylesheet>
<style>
*{box-sizing:border-box}body{font-family:"Hind Siliguri","Segoe UI",system-ui,sans-serif;margin:0;color:#fff;min-height:100vh;background:linear-gradient(135deg,var(--b1),var(--b2) 55%,var(--b1));background-attachment:fixed}
body{--b1:#03170f;--b2:#0f3b2c;--a:#10b981;--a2:#0d9488}
body.purple{--b1:#160b2e;--b2:#3b1163;--a:#8b5cf6;--a2:#ec4899}body.blue{--b1:#04122e;--b2:#0b2a5b;--a:#38bdf8;--a2:#6366f1}body.pink{--b1:#2b0718;--b2:#5b1030;--a:#f472b6;--a2:#fb923c}
.orb{position:fixed;border-radius:50%;filter:blur(70px);opacity:.5;pointer-events:none}.o1{width:420px;height:420px;background:var(--a);top:-140px;right:-80px}.o2{width:360px;height:360px;background:var(--a2);bottom:-120px;left:-80px}
main{max-width:var(--width,1080px);font-size:var(--font,16px);margin:auto;padding:28px 18px 60px;position:relative}
.glass{background:rgba(255,255,255,var(--glass,.10));backdrop-filter:blur(var(--blur,18px)) saturate(150%);border:1px solid rgba(255,255,255,.22);border-radius:var(--radius,24px);box-shadow:0 18px 50px rgba(0,0,0,.35)}
header{display:flex;gap:16px;align-items:center;padding:20px 22px;background:linear-gradient(90deg,rgba(6,95,70,.75),rgba(19,78,74,.65));backdrop-filter:blur(18px);border:1px solid rgba(255,255,255,.25);border-radius:24px}
.logo{width:64px;height:64px;border-radius:20px;display:grid;place-items:center;font-size:32px;background:linear-gradient(135deg,var(--a),var(--a2))}
h1{margin:0;font-size:32px}header p{margin:4px 0 0;opacity:.85}.pill{margin-left:auto;background:rgba(16,185,129,.25);border:1px solid #34d399;padding:6px 14px;border-radius:999px;font-size:13px}
button{font:inherit;color:#fff;border:1px solid rgba(255,255,255,.25);background:rgba(255,255,255,.10);backdrop-filter:blur(12px);padding:10px 18px;border-radius:999px;cursor:pointer}
button:hover{background:rgba(255,255,255,.2)}button.on,.primary{background:linear-gradient(135deg,var(--a),var(--a2));border-color:transparent;font-weight:700}
.tabs,.themes,.chips{display:flex;gap:8px;margin:18px 0;flex-wrap:wrap}.card{padding:22px;margin:16px 0}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:14px}label{font-size:13px;font-weight:600;opacity:.92}
input,select{width:100%;font:inherit;color:#fff;background:rgba(255,255,255,.12);border:1px solid rgba(255,255,255,.3);border-radius:14px;padding:12px 14px;outline:none;margin-top:6px}
input::placeholder{color:rgba(255,255,255,.55)}option{color:#111}.big{font-size:19px;padding:16px}
.res{padding:18px 20px;margin:12px 0}.badge{display:inline-block;padding:3px 12px;border-radius:999px;font-size:12px;font-weight:700;background:linear-gradient(135deg,var(--a),var(--a2))}
.res p{opacity:.9;line-height:1.65}small{opacity:.65;word-break:break-all}.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:14px}
.stat{padding:18px}.stat b{font-size:30px;display:block}.bar{height:10px;background:rgba(255,255,255,.15);border-radius:99px;overflow:hidden}.bar i{display:block;height:100%;background:linear-gradient(90deg,var(--a),var(--a2))}
table{width:100%;border-collapse:collapse}td,th{padding:10px;border-bottom:1px solid rgba(255,255,255,.15);text-align:left}a{color:#fff}.drop{border:2px dashed rgba(255,255,255,.4);border-radius:18px;padding:24px;text-align:center}
</style><div class="orb o1"></div><div class="orb o2"></div><main>
<header><div class=logo>🗄️🔍</div><div><h1>Digital Center Data Search</h1><p>হাজার হাজার PDF-এর মধ্যে নাম, জন্মতারিখ, বাবা-মায়ের নাম, দলিল নম্বর দিয়ে দ্রুত খুঁজুন</p></div><span class=pill>● সার্চ ইনডেক্স সক্রিয়</span></header>
<div class=themes id=themes></div>
<nav class=tabs><button data-tab=search class=on>🔍 অনুসন্ধান</button><button data-tab=library>📚 ডকুমেন্ট লাইব্রেরি</button><button data-tab=status>📊 ইনডেক্স স্ট্যাটাস</button><button data-tab=test>🧪 টেস্ট মোড</button></nav>
<section id=tab-search>
<div class="glass card"><h2>ভোটার / দলিল রেকর্ড অনুসন্ধান করুন</h2>
<p><input class=big id=q placeholder="নাম, পিতা-মাতার নাম, জন্মতারিখ বা যেকোনো শব্দ…"></p>
<div class=chips><span>দ্রুত টেস্ট:</span><button onclick="quick('ডামি রহিম')">ডামি রহিম</button><button onclick="quick('১২৩৪৫')">১২৩৪৫</button><button onclick="quick('12345')">12345</button></div>
<h3>এলাকা ধাপে ধাপে বেছে নিন</h3><div class=grid>
<label>জেলা<input id=district placeholder="জেলা"></label><label>উপজেলা<input id=upazila placeholder="উপজেলা"></label>
<label>ইউনিয়ন / পৌরসভা<input id=union placeholder="ইউনিয়ন"></label><label>গ্রাম / ভোটার এলাকা<input id=village placeholder="গ্রাম"></label>
<label>লিঙ্গ<select id=cat><option value=all>সব লিঙ্গ</option><option value=male>পুরুষ</option><option value=female>মহিলা</option><option value=general>সাধারণ / দলিল</option></select></label></div>
<div class=grid style=margin-top:14px>
<label>নাম<input id=name></label><label>জন্মতারিখ<input id=dob placeholder="01/01/2000"></label>
<label>পিতার নাম<input id=father></label><label>মাতার নাম<input id=mother></label>
<label>ভোটার / দলিল নম্বর<input id=no></label><label>সার্বিক কি-ওয়ার্ড / ঠিকানা<input id=keyword></label></div>
<div class=chips><b>সার্চ মোড:</b><button data-mode=partial class=on>আংশিক মিল</button><button data-mode=exact>হুবহু মিল</button><button data-mode=fuzzy>বানান সহনশীল</button>
<button onclick=clearF()>ফিল্টার মুছুন</button><button class=primary onclick=go()>অনুসন্ধান করুন</button>
<a id=expCsv href="/api/export/csv"><button>ফলাফল CSV</button></a><a id=expJson href="/api/export/json"><button>JSON</button></a></div>
<div id=meta></div><div id=r></div></div></section>
<section id=tab-library style=display:none><div class="glass card"><h2>নতুন PDF / ডকুমেন্ট আপলোড করুন</h2>
<div class=drop id=drop>একসাথে এক বা একাধিক ফাইল টেনে এনে ফেলুন, অথবা নিচে নির্বাচন করুন<br><small>PDF / CSV / JSON / TXT — ফাইল স্থায়ীভাবে অফলাইনে থাকে, স্বয়ংক্রিয় ইনডেক্স হয়</small></div>
<form method=post action=/upload enctype=multipart/form-data><div class=grid style=margin-top:14px>
<label>বিভাগ<select name=cat><option value=male>পুরুষ (male)</option><option value=female>মহিলা (female)</option><option value=general>সাধারণ / দলিল</option></select></label>
<label>ফাইল<input type=file name=f id=file multiple accept=".pdf,.csv,.json,.txt"></label></div>
<p><button class=primary>আপলোড ও ইনডেক্স করুন</button> <a href=/reindex><button type=button>পুনরায় ইনডেক্স করুন</button></a></p></form>
<p><small>Google Drive থেকে ডাউনলোড করে এখানে আপলোড করলেই অফলাইনে খোঁজা যাবে।</small></p></div>
<div class="glass card"><h2>ইনডেক্সকৃত ডকুমেন্টস</h2><div id=docs></div></div></section>
<section id=tab-status style=display:none><div class=stats id=stats></div>
<div class="glass card"><h3>লাইভ ইনডেক্সিং অগ্রগতি</h3><div class=bar><i id=prog style=width:100%></i></div><p id=progT></p><button onclick=loadStats()>রিফ্রেশ করুন</button></div>
<div class="glass card"><h3>ভোটার / ডেটা এক্সপোর্ট</h3><p>বাংলা ফন্টসহ Excel-এ ব্যবহারের জন্য CSV (UTF-8 BOM) অথবা JSON ডাউনলোড করুন।</p>
<a href="/api/export/csv?all=1"><button class=primary>CSV ফাইল ডাউনলোড</button></a> <a href="/api/export/json"><button>JSON ফাইল ডাউনলোড</button></a></div>
<div class="glass card"><h3>লোকাল প্রাইভেসি মোড: সক্রিয়</h3><p>সব ডেটা এই কম্পিউটারের লোকাল ফোল্ডারেই থাকে। কোনো ব্যক্তিগত ডেটা তৃতীয় পক্ষের ক্লাউডে পাঠানো হয় না।</p></div></section>
<section id=tab-test style=display:none><div class="glass card"><h2>সিস্টেম ভেরিফিকেশন ও টেস্ট প্যানেল</h2>
<p>ডামি ডেটা দিয়ে ১-ক্লিকে টেস্ট করুন।</p><div id=tests></div><p><button class=primary onclick=runTests()>একসাথে সব টেস্ট চালান</button></p></div></section>
<div class="glass card"><a href="/account"><button class=primary>👤 Google Login • Drive Sync • লাইসেন্স • OCR</button></a></div>
<div class="glass card"><button onclick="cust.style.display=cust.style.display=='none'?'block':'none'">⚙ কাস্টমাইজ করুন (রঙ • Blur • Radius • Font • Layout)</button>
<div id=cust style=display:none><div class=grid style=margin-top:14px>
<label>রঙ ১<input type=color id=cA></label><label>রঙ ২<input type=color id=cA2></label>
<label>Blur <span id=vBlur></span><input type=range id=cBlur min=0 max=40></label>
<label>Radius <span id=vRad></span><input type=range id=cRad min=0 max=40></label>
<label>Font <span id=vFont></span><input type=range id=cFont min=13 max=22></label>
<label>Layout<select id=cLayout><option value=1080>Comfortable</option><option value=820>Compact</option><option value=1280>Wide</option></select></label></div>
<p><button onclick="localStorage.removeItem('cust');location.reload()">↺ Default</button></p></div>
<p><button onclick=checkUpdate()>⬆ আপডেট চেক করুন • v1.0.0</button> <span id=upd></span></p></div>
</main><script>
let mode='partial';const $=id=>document.getElementById(id);const esc=s=>String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;');
const TH=[['','💚 সবুজ'],['purple','💜 বেগুনি'],['blue','💙 নীল'],['pink','🩷 গোলাপি']];
function themes(){$('themes').innerHTML=TH.map(t=>'<button class="'+(document.body.className==t[0]?'on':'')+'" onclick="setTheme(\''+t[0]+'\')">'+t[1]+'</button>').join('')}
function setTheme(t){document.body.className=t;localStorage.theme=t;themes()}document.body.className=localStorage.theme||'';themes();
document.querySelectorAll('[data-tab]').forEach(b=>b.onclick=()=>{document.querySelectorAll('[data-tab]').forEach(x=>x.classList.toggle('on',x==b));
['search','library','status','test'].forEach(t=>$('tab-'+t).style.display=t==b.dataset.tab?'block':'none');if(b.dataset.tab=='library')loadDocs();if(b.dataset.tab=='status')loadStats()});
document.querySelectorAll('[data-mode]').forEach(b=>b.onclick=()=>{mode=b.dataset.mode;document.querySelectorAll('[data-mode]').forEach(x=>x.classList.toggle('on',x==b));go()});
function params(){const p=new URLSearchParams({mode});['q','name','father','mother','dob','no','keyword','district','upazila','union','village','cat'].forEach(k=>{if($(k).value.trim())p.set(k,$(k).value.trim())});return p}
function quick(v){$('q').value=v;go()}function clearF(){['q','name','father','mother','dob','no','keyword','district','upazila','union','village'].forEach(k=>$(k).value='');$('cat').value='all';go()}
let timer;document.querySelectorAll('input').forEach(i=>i.addEventListener('input',()=>{clearTimeout(timer);timer=setTimeout(go,250)}));
async function go(){const p=params();$('expCsv').href='/api/export/csv?'+p;$('expJson').href='/api/export/json?'+p;
 if([...p.keys()].length<=2){$('r').innerHTML='';$('meta').innerHTML='';return}
 $('meta').textContent='অনুসন্ধান চলছে...';const d=await(await fetch('/api/search?'+p)).json();
 $('meta').innerHTML='<b>'+d.count+'টি রেকর্ড পাওয়া গেছে</b> ('+d.ms+' মিলি-সেকেন্ডে)';
 const bn={male:'👨 পুরুষ',female:'👩 মহিলা',general:'📄 সাধারণ'};
 $('r').innerHTML=d.results.length?d.results.map(x=>'<div class="glass res"><span class=badge>'+bn[x.Cat]+'</span> <b>'+esc(x.Name)+'</b> <small>পৃষ্ঠা: '+x.Pages+' • রেকর্ড: '+x.Records+'</small><p>'+esc(x.Snippet)+'</p><small>'+esc(x.Path)+'</small><p><a target=_blank href="/file?path='+encodeURIComponent(x.Path)+'"><button>মূল PDF পৃষ্ঠা / ফাইল খুলুন</button></a> <button onclick="navigator.clipboard.writeText(\''+esc(x.Name)+'\')">নাম কপি করুন</button> <button onclick="family()">পরিবারের রেকর্ড</button></p></div>').join('')
 :'<div class="glass res">কোনো রেকর্ড পাওয়া যায়নি। অন্য বানানে বা আংশিক তথ্য দিয়ে চেষ্টা করুন।</div>'}
async function family(){const f=$('father').value,m=$('mother').value;if(!f&&!m){alert('পিতা ও মাতার নাম লিখলে একই পরিবারের রেকর্ড আসবে');return}
 const d=await(await fetch('/api/related-family?father='+encodeURIComponent(f)+'&mother='+encodeURIComponent(m))).json();
 alert('একই পিতা-মাতার রেকর্ড: '+d.length+'টি ফাইলে পাওয়া গেছে')}
async function loadDocs(){const d=await(await fetch('/api/documents')).json();
 $('docs').innerHTML=d.length?'<table><tr><th>ফাইলের নাম</th><th>বিভাগ</th><th>রেকর্ড</th><th>পৃষ্ঠা</th><th>আকার</th><th>অ্যাকশন</th></tr>'+d.map(x=>'<tr><td>'+esc(x.Name)+'</td><td>'+x.Cat+'</td><td>'+x.Records+'</td><td>'+x.Pages+'</td><td>'+Math.round(x.Size/1024)+' KB</td><td><a target=_blank href="/file?path='+encodeURIComponent(x.Path)+'">খুলুন</a> • <a href="#" onclick="delDoc(\''+encodeURIComponent(x.Path)+'\');return false">মুছে ফেলুন</a></td></tr>').join('')+'</table><p>মোট '+d.length+'টি ডকুমেন্ট • সম্পন্ন</p>':'কোনো ডকুমেন্ট ইনডেক্স করা নেই।'}
async function delDoc(p){if(confirm('নিশ্চিত এই ডকুমেন্ট মুছে ফেলতে চান?')){await fetch('/api/delete?path='+p);loadDocs()}}
async function loadStats(){const d=await(await fetch('/api/stats')).json();
 $('stats').innerHTML=[['মোট রেকর্ড',d.records],['ইনডেক্সকৃত ফাইল',d.files],['মোট পৃষ্ঠা',d.pages],['ডাটাবেজ সাইজ',Math.round(d.size/1024)+' KB']].map(x=>'<div class="glass stat"><small>'+x[0]+'</small><b>'+x[1]+'</b></div>').join('');
 $('progT').textContent='মোট '+d.files+'টি ফাইলের মধ্যে সম্পন্ন '+d.files+'টি (100%) • পুরুষ '+(d.cats.male||0)+' • মহিলা '+(d.cats.female||0)+' • সাধারণ '+(d.cats.general||0)}
const TESTS=[['বাংলা নাম','ডামি রহিম'],['বাংলা ডিজিট','১২৩৪৫'],['ইংরেজি ডিজিট','12345'],['পিতার নাম','ডামি করিম'],['আংশিক মিল','রহিম']];
$('tests').innerHTML=TESTS.map((t,i)=>'<p>'+t[0]+' — <b>'+t[1]+'</b> <span id=test'+i+'></span></p>').join('');
async function runTests(){for(let i=0;i<TESTS.length;i++){const d=await(await fetch('/api/search?q='+encodeURIComponent(TESTS[i][1]))).json();
 $('test'+i).textContent=d.count?'✓ পাস ('+d.count+'টি রেকর্ড)':'✗ ব্যর্থ'}}
const drop=$('drop');drop.ondragover=e=>{e.preventDefault();drop.style.background='rgba(255,255,255,.15)'};
drop.ondrop=e=>{e.preventDefault();$('file').files=e.dataTransfer.files;drop.textContent=e.dataTransfer.files.length+'টি ফাইল নির্বাচিত — আপলোড বোতাম চাপুন'};
async function checkUpdate(){upd.textContent='চেক হচ্ছে…';try{let d=await(await fetch('/update/check')).json();
 if(d.newer)upd.innerHTML='নতুন সংস্করণ '+d.tag+' <button class=primary onclick=doUpdate()>এখনই আপডেট করুন</button>';else upd.textContent='সর্বশেষ সংস্করণে আছেন ✓'}catch(e){upd.textContent='আপডেট চেক হয়নি'}}
async function doUpdate(){upd.textContent='ডাউনলোড হচ্ছে…';let d=await(await fetch('/update/apply',{method:'POST'})).json();upd.textContent=d.msg||'হয়ে গেছে'}checkUpdate();
function applyCust(c){const r=document.documentElement.style;if(c.a)r.setProperty('--a',c.a);if(c.a2)r.setProperty('--a2',c.a2);
 r.setProperty('--blur',(c.blur??18)+'px');r.setProperty('--radius',(c.rad??24)+'px');r.setProperty('--font',(c.font??16)+'px');r.setProperty('--width',(c.width??1080)+'px');
 cBlur.value=c.blur??18;cRad.value=c.rad??24;cFont.value=c.font??16;cLayout.value=c.width??1080;
 vBlur.textContent=cBlur.value+'px';vRad.textContent=cRad.value+'px';vFont.textContent=cFont.value+'px'}
let CUST=JSON.parse(localStorage.cust||'{}');applyCust(CUST);
function saveCust(){CUST={a:cA.value,a2:cA2.value,blur:+cBlur.value,rad:+cRad.value,font:+cFont.value,width:+cLayout.value};localStorage.cust=JSON.stringify(CUST);applyCust(CUST)}
[cA,cA2,cBlur,cRad,cFont,cLayout].forEach(e=>e.oninput=saveCust);
</script>
`

func jsonW(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func main() {
	exe, _ := os.Executable()
	base = filepath.Dir(exe)
	if _, err := os.Stat(filepath.Join(base, "data")); err != nil {
		if wd, err := os.Getwd(); err == nil {
			base = wd
		}
	}
	for _, c := range []string{"male", "female", "general"} {
		os.MkdirAll(filepath.Join(base, "data", c), 0755)
	}
	empty := true
	for _, c := range []string{"male", "female", "general"} {
		e, _ := os.ReadDir(filepath.Join(base, "data", c))
		if len(e) > 0 {
			empty = false
		}
	}
	if empty {
		os.WriteFile(filepath.Join(base, "data", "male", "sample_dummy.csv"), []byte("name,father,mother,dob,voter_no,address\nডামি রহিম উদ্দিন,ডামি করিম,ডামি রহিমা,01/01/2000,12345,ডামি গ্রাম\nডামি সাকিব,ডামি করিম,ডামি রহিমা,02/02/2002,12346,ডামি গ্রাম\n"), 0644)
		os.WriteFile(filepath.Join(base, "data", "female", "sample_dummy.csv"), []byte("name,father,mother,dob,voter_no,address\nডামি ফাতেমা বেগম,ডামি হাসান,ডামি আয়েশা,03/03/2001,67890,ডামি গ্রাম\n"), 0644)
		os.WriteFile(filepath.Join(base, "data", "general", "sample_dummy.txt"), []byte("ডামি দলিল নম্বর 12345, মালিক ডামি রহিম উদ্দিন, পিতা ডামি করিম\n"), 0644)
	}
	scan()
	registerFoundation()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html;charset=utf-8")
		io.WriteString(w, page)
	})
	vals := func(r *http.Request) map[string]string {
		m := map[string]string{}
		for k := range r.URL.Query() {
			m[k] = r.URL.Query().Get(k)
		}
		return m
	}
	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		res := doSearch(vals(r))
		if res == nil {
			res = []Res{}
		}
		jsonW(w, res)
	})
	http.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		t0 := time.Now()
		res := doSearch(vals(r))
		if res == nil {
			res = []Res{}
		}
		jsonW(w, map[string]interface{}{"results": res, "count": len(res), "ms": time.Since(t0).Milliseconds()})
	})
	http.HandleFunc("/api/related-family", func(w http.ResponseWriter, r *http.Request) {
		m := vals(r)
		m["q"] = m["father"] + " " + m["mother"]
		res := doSearch(m)
		if res == nil {
			res = []Res{}
		}
		jsonW(w, res)
	})
	http.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		n := len(docs)
		mu.Unlock()
		jsonW(w, map[string]int{"files": n})
	})
	http.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		rec, pg := 0, 0
		var sz int64
		cats := map[string]int{}
		for _, d := range docs {
			rec += d.Records
			pg += d.Pages
			sz += d.Size
			cats[d.Cat]++
		}
		jsonW(w, map[string]interface{}{"files": len(docs), "records": rec, "pages": pg, "size": sz, "cats": cats, "version": VERSION})
	})
	http.HandleFunc("/api/documents", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		type D struct {
			Name, Cat, Path string
			Size, Mod       int64
			Pages, Records  int
		}
		out := []D{}
		for _, d := range docs {
			out = append(out, D{d.Name, d.Cat, d.Path, d.Size, d.Mod, d.Pages, d.Records})
		}
		jsonW(w, out)
	})
	http.HandleFunc("/api/delete", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("path")
		mu.Lock()
		ok := false
		for _, d := range docs {
			if d.Path == p {
				os.Remove(p)
				ok = true
			}
		}
		mu.Unlock()
		scan()
		jsonW(w, map[string]bool{"ok": ok})
	})
	http.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("path")
		mu.Lock()
		ok := false
		for _, d := range docs {
			if d.Path == p {
				ok = true
			}
		}
		mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, p)
	})
	http.HandleFunc("/api/export/csv", func(w http.ResponseWriter, r *http.Request) {
		res := doSearch(vals(r))
		if len(res) == 0 && r.URL.Query().Get("all") == "1" {
			mu.Lock()
			for _, d := range docs {
				res = append(res, Res{d.Name, d.Cat, d.Path, d.Text, d.Pages, d.Records, d.Size})
			}
			mu.Unlock()
		}
		w.Header().Set("Content-Type", "text/csv;charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment;filename=export.csv")
		w.Write([]byte("\xef\xbb\xbf"))
		cw := csv.NewWriter(w)
		cw.Write([]string{"file", "category", "pages", "records", "text"})
		for _, x := range res {
			cw.Write([]string{x.Name, x.Cat, strconv.Itoa(x.Pages), strconv.Itoa(x.Records), x.Snippet})
		}
		cw.Flush()
	})
	http.HandleFunc("/api/export/json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", "attachment;filename=export.json")
		res := doSearch(vals(r))
		if res == nil {
			res = []Res{}
		}
		jsonW(w, res)
	})
	http.HandleFunc("/reindex", func(w http.ResponseWriter, r *http.Request) { scan(); http.Redirect(w, r, "/", 302) })
	http.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		r.ParseMultipartForm(256 << 20)
		cat := r.FormValue("cat")
		if cat != "male" && cat != "female" {
			cat = "general"
		}
		for _, fh := range r.MultipartForm.File["f"] {
			src, _ := fh.Open()
			dst, _ := os.Create(filepath.Join(base, "data", cat, filepath.Base(fh.Filename)))
			io.Copy(dst, src)
			src.Close()
			dst.Close()
		}
		scan()
		http.Redirect(w, r, "/", 302)
	})
	http.HandleFunc("/update/check", func(w http.ResponseWriter, r *http.Request) {
		tag, url := fetchLatest()
		jsonW(w, map[string]interface{}{"tag": tag, "url": url, "newer": newer(tag) && url != "", "version": VERSION})
	})
	http.HandleFunc("/update/apply", func(w http.ResponseWriter, r *http.Request) {
		_, url := fetchLatest()
		if url == "" {
			jsonW(w, map[string]string{"msg": "আপডেট পাওয়া যায়নি"})
			return
		}
		resp, err := http.Get(url)
		if err != nil {
			jsonW(w, map[string]string{"msg": "ডাউনলোড হয়নি"})
			return
		}
		defer resp.Body.Close()
		exe, _ := os.Executable()
		tmp := exe + ".new"
		f, err := os.Create(tmp)
		if err != nil {
			jsonW(w, map[string]string{"msg": "সেভ হয়নি"})
			return
		}
		io.Copy(f, resp.Body)
		f.Close()
		if runtime.GOOS == "windows" {
			bat := filepath.Join(filepath.Dir(exe), "update.bat")
			os.WriteFile(bat, []byte("@echo off\r\ntimeout /t 2 /nobreak >nul\r\nmove /y \""+tmp+"\" \""+exe+"\"\r\nstart \"\" \""+exe+"\"\r\ndel \"%~f0\"\r\n"), 0644)
			exec.Command("cmd", "/c", "start", "", bat).Start()
			jsonW(w, map[string]string{"msg": "আপডেট হচ্ছে…"})
			go func() { time.Sleep(800 * time.Millisecond); os.Exit(0) }()
		} else {
			os.Rename(tmp, exe)
			jsonW(w, map[string]string{"msg": "আপডেট সেভ হয়েছে"})
		}
	})
	ln, err := net.Listen("tcp", "127.0.0.1:8765")
	if err != nil {
		ln, _ = net.Listen("tcp", "127.0.0.1:0")
	}
	url := "http://" + ln.Addr().String() + "/"
	fmt.Println("Digital Center Data Search:", url)
	if runtime.GOOS == "windows" {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	} else if os.Getenv("NO_BROWSER") == "" {
		exec.Command("xdg-open", url).Start()
	}
	http.Serve(ln, nil)
}
func newer(tag string) bool {
	a := strings.Split(strings.TrimPrefix(strings.TrimSpace(tag), "v"), ".")
	b := strings.Split(VERSION, ".")
	for i := 0; i < 3; i++ {
		x, y := 0, 0
		if i < len(a) {
			x, _ = strconv.Atoi(regexp.MustCompile(`[^0-9]`).ReplaceAllString(a[i], ""))
		}
		y, _ = strconv.Atoi(b[i])
		if x != y {
			return x > y
		}
	}
	return false
}
func fetchLatest() (string, string) {
	req, _ := http.NewRequest("GET", UPDATE_API, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	cl := &http.Client{Timeout: 10 * time.Second}
	resp, err := cl.Do(req)
	if err != nil {
		return "", ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", ""
	}
	var j struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			URL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if json.NewDecoder(resp.Body).Decode(&j) != nil {
		return "", ""
	}
	for _, a := range j.Assets {
		if strings.HasSuffix(strings.ToLower(a.URL), ".exe") {
			return j.Tag, a.URL
		}
	}
	return j.Tag, ""
}
