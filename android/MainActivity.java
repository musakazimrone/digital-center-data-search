package com.digitalcentre.datasearch;
import android.app.*;import android.content.*;import android.database.Cursor;import android.graphics.*;import android.graphics.drawable.*;import android.net.Uri;import android.os.Bundle;import android.provider.OpenableColumns;import android.text.*;import android.view.*;import android.widget.*;
import java.io.*;import java.net.*;import java.util.*;import java.util.regex.*;import java.util.zip.*;import java.security.*;import java.security.spec.*;
public class MainActivity extends Activity{
 EditText q,fName,fFather,fMother,fDob,fNo,fKeyword,fDistrict,fUpazila,fUnion,fVillage;String mode="partial";LinearLayout advPanel,libPanel,statPanel,testPanel;TextView libText,statText,testText;ListView list;TextView status,statFiles;ArrayAdapter<String> ad;List<String> rows=new ArrayList<>();String[] cats={"male","female","general"};
 String sel="সব";static final String VERSION="1.0.0";static final String UPDATE_API="https://api.github.com/repos/musakazimroni/digital-center-data-search/releases/latest";Button updBtn;TextView fndStatus;String pkceVerifier="";int theme=0;int glassA=46,radiusAdd=0,fontPct=100,compact=0;LinearLayout custPanel;LinearLayout root,chipRow,themeRow;Button imp,drive;TextView title,sub;
 // themes: purple, blue, pink, emerald  {bg1,bg2,accent,accent2}
 int[][] TH={{0xFF03170F,0xFF0F3B2C,0xFF10B981,0xFF0D9488},{0xFF160B2E,0xFF3B1163,0xFF8B5CF6,0xFFEC4899},{0xFF04122E,0xFF0B2A5B,0xFF38BDF8,0xFF6366F1},{0xFF2B0718,0xFF5B1030,0xFFF472B6,0xFFFB923C}};
 String[] THN={"💚 সবুজ","💜 বেগুনি","💙 নীল","🩷 গোলাপি"};
 static class Doc{String name,cat,text,low;}
 List<Doc> docs=new ArrayList<>();
 String norm(String s){String b="০১২৩৪৫৬৭৮৯";for(int i=0;i<10;i++)s=s.replace(b.charAt(i),(char)('0'+i));return s.toLowerCase(Locale.ROOT);}
 int dp(int v){return (int)(v*getResources().getDisplayMetrics().density);}
 GradientDrawable glass(int radius){GradientDrawable g=new GradientDrawable();g.setColor((glassA<<24)|0x00FFFFFF);g.setCornerRadius(dp(Math.max(4,radius+radiusAdd)));g.setStroke(dp(1),0x59FFFFFF);return g;}
 GradientDrawable grad(int c1,int c2,int radius){GradientDrawable g=new GradientDrawable(GradientDrawable.Orientation.TL_BR,new int[]{c1,c2});g.setCornerRadius(dp(radius));return g;}
 TextView tv(String s,float size,int color,boolean bold){TextView t=new TextView(this);t.setText(s);t.setTextSize(size*fontPct/100f);t.setTextColor(color);if(bold)t.setTypeface(Typeface.DEFAULT_BOLD);return t;}
 protected void onCreate(Bundle s){super.onCreate(s);
  theme=getSharedPreferences("ui",0).getInt("theme",0);glassA=getSharedPreferences("ui",0).getInt("glassA",46);radiusAdd=getSharedPreferences("ui",0).getInt("radiusAdd",0);fontPct=getSharedPreferences("ui",0).getInt("fontPct",100);compact=getSharedPreferences("ui",0).getInt("compact",0);int _sa=getSharedPreferences("ui",0).getInt("accent"+theme,0);if(_sa!=0)TH[theme][2]=_sa;
  ScrollView sv=new ScrollView(this);root=new LinearLayout(this);root.setOrientation(LinearLayout.VERTICAL);root.setPadding(dp(compact==1?10:18),dp(compact==1?14:26),dp(compact==1?10:18),dp(18));
  // header
  LinearLayout head=new LinearLayout(this);head.setOrientation(LinearLayout.HORIZONTAL);head.setGravity(Gravity.CENTER_VERTICAL);
  TextView logo=tv("🗄",26,0xFFFFFFFF,true);logo.setGravity(Gravity.CENTER);logo.setBackground(grad(TH[theme][2],TH[theme][3],16));
  head.addView(logo,new LinearLayout.LayoutParams(dp(56),dp(56)));
  LinearLayout ht=new LinearLayout(this);ht.setOrientation(LinearLayout.VERTICAL);ht.setPadding(dp(14),0,0,0);
  title=tv("Digital Center\nData Search",23,0xFFFFFFFF,true);title.setLineSpacing(0,1.05f);ht.addView(title);
  sub=tv("হাজার হাজার PDF-এ নাম, জন্মতারিখ, বাবা-মায়ের নামে খুঁজুন • ইনডেক্স সক্রিয়",12,0xCCFFFFFF,false);ht.addView(sub);
  head.addView(ht);root.addView(head);
  // theme switcher
  themeRow=new LinearLayout(this);themeRow.setPadding(0,dp(16),0,0);root.addView(themeRow);buildThemes();
  Button cust=new Button(this);cust.setText("⚙  কাস্টমাইজ করুন (রঙ • Blur • Radius • Font • Layout)");cust.setAllCaps(false);cust.setTextColor(0xFFFFFFFF);cust.setBackground(glass(16));
  LinearLayout.LayoutParams cup=new LinearLayout.LayoutParams(-1,dp(46));cup.topMargin=dp(10);root.addView(cust,cup);
  custPanel=new LinearLayout(this);custPanel.setOrientation(LinearLayout.VERTICAL);custPanel.setBackground(glass(20));custPanel.setPadding(dp(16),dp(12),dp(16),dp(12));custPanel.setVisibility(View.GONE);
  LinearLayout.LayoutParams cpp=new LinearLayout.LayoutParams(-1,-2);cpp.topMargin=dp(10);root.addView(custPanel,cpp);
  cust.setOnClickListener(v->custPanel.setVisibility(custPanel.getVisibility()==View.VISIBLE?View.GONE:View.VISIBLE));
  buildCust();
  // search glass card
  LinearLayout card=new LinearLayout(this);card.setOrientation(LinearLayout.VERTICAL);card.setBackground(glass(24));card.setPadding(dp(16),dp(16),dp(16),dp(16));
  LinearLayout.LayoutParams cp=new LinearLayout.LayoutParams(-1,-2);cp.topMargin=dp(16);card.setLayoutParams(cp);
  card.addView(tv("🔍  নাম, দলিল নম্বর বা যেকোনো শব্দ",13,0xE6FFFFFF,true));
  q=new EditText(this);q.setHint("এখানে লিখুন… যেমন: রহিম অথবা ১২৩৪৫");q.setHintTextColor(0x99FFFFFF);q.setTextColor(0xFFFFFFFF);q.setTextSize(17);
  q.setBackground(glass(16));q.setPadding(dp(14),dp(13),dp(14),dp(13));q.setSingleLine(true);
  LinearLayout.LayoutParams qp=new LinearLayout.LayoutParams(-1,-2);qp.topMargin=dp(10);card.addView(q,qp);
  chipRow=new LinearLayout(this);chipRow.setPadding(0,dp(12),0,0);card.addView(chipRow);buildChips();
  root.addView(card);
  // tabs: search / library / status / test (website UI)
  LinearLayout tabRow=new LinearLayout(this);tabRow.setPadding(0,dp(14),0,0);root.addView(tabRow);
  String[] tabN={"🔍 অনুসন্ধান","📚 লাইব্রেরি","📊 স্ট্যাটাস","🧪 টেস্ট"};
  for(int i=0;i<4;i++){final int ti=i;Button tb=new Button(this);tb.setText(tabN[i]);tb.setAllCaps(false);tb.setTextSize(11);tb.setTextColor(0xFFFFFFFF);tb.setBackground(glass(18));
   LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(0,dp(44),1);if(i>0)lp.leftMargin=dp(6);tabRow.addView(tb,lp);
   tb.setOnClickListener(v->{libPanel.setVisibility(ti==1?View.VISIBLE:View.GONE);statPanel.setVisibility(ti==2?View.VISIBLE:View.GONE);testPanel.setVisibility(ti==3?View.VISIBLE:View.GONE);advPanel.setVisibility(ti==0?View.VISIBLE:View.GONE);refreshPanels();});}
  advPanel=new LinearLayout(this);advPanel.setOrientation(LinearLayout.VERTICAL);advPanel.setBackground(glass(24));advPanel.setPadding(dp(16),dp(14),dp(16),dp(14));
  LinearLayout.LayoutParams ap=new LinearLayout.LayoutParams(-1,-2);ap.topMargin=dp(12);root.addView(advPanel,ap);
  advPanel.addView(tv("এলাকা ধাপে ধাপে ও উন্নত ফিল্টার",14,0xFFFFFFFF,true));
  fDistrict=field(advPanel,"জেলা");fUpazila=field(advPanel,"উপজেলা");fUnion=field(advPanel,"ইউনিয়ন / পৌরসভা");fVillage=field(advPanel,"গ্রাম / ভোটার এলাকা");
  fName=field(advPanel,"নাম");fDob=field(advPanel,"জন্মতারিখ (01/01/2000)");fFather=field(advPanel,"পিতার নাম");fMother=field(advPanel,"মাতার নাম");
  fNo=field(advPanel,"ভোটার / দলিল নম্বর");fKeyword=field(advPanel,"সার্বিক কি-ওয়ার্ড / ঠিকানা");
  LinearLayout modeRow=new LinearLayout(this);modeRow.setPadding(0,dp(10),0,0);advPanel.addView(modeRow);
  String[][] modes={{"partial","আংশিক মিল"},{"exact","হুবহু মিল"},{"fuzzy","বানান সহনশীল"}};
  for(String[] m:modes){Button mb=new Button(this);mb.setText(m[1]);mb.setAllCaps(false);mb.setTextSize(11);mb.setTextColor(0xFFFFFFFF);mb.setBackground(glass(18));
   LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(0,dp(42),1);lp.leftMargin=dp(4);lp.rightMargin=dp(4);modeRow.addView(mb,lp);
   mb.setOnClickListener(v->{mode=m[0];search();Toast.makeText(this,"সার্চ মোড: "+m[1],Toast.LENGTH_SHORT).show();});}
  LinearLayout actRow=new LinearLayout(this);actRow.setPadding(0,dp(10),0,0);advPanel.addView(actRow);
  Button clearB=actBtn(actRow,"ফিল্টার মুছুন");clearB.setOnClickListener(v->{q.setText("");for(EditText e:new EditText[]{fName,fFather,fMother,fDob,fNo,fKeyword,fDistrict,fUpazila,fUnion,fVillage})e.setText("");search();});
  Button expB=actBtn(actRow,"ফলাফল CSV এক্সপোর্ট");expB.setOnClickListener(v->exportCsv());
  Button famB=actBtn(actRow,"পরিবারের রেকর্ড");famB.setOnClickListener(v->family());
  libPanel=panel(root);libText=tv("",13,0xFFFFFFFF,false);libPanel.addView(tv("📚 ডকুমেন্ট লাইব্রেরি",16,0xFFFFFFFF,true));libPanel.addView(libText);
  Button reB=new Button(this);reB.setText("পুনরায় ইনডেক্স করুন");reB.setAllCaps(false);reB.setTextColor(0xFFFFFFFF);reB.setBackground(glass(16));libPanel.addView(reB);
  reB.setOnClickListener(v->{scan();refreshPanels();Toast.makeText(this,"ইনডেক্স সম্পন্ন ✓",Toast.LENGTH_SHORT).show();});
  statPanel=panel(root);statText=tv("",14,0xFFFFFFFF,false);statPanel.addView(tv("📊 ইনডেক্স স্ট্যাটাস",16,0xFFFFFFFF,true));statPanel.addView(statText);
  statPanel.addView(tv("লোকাল প্রাইভেসি মোড: সক্রিয় — ডেটা এই ফোনেই থাকে, ক্লাউডে যায় না।",12,0xCCFFFFFF,false));
  testPanel=panel(root);testText=tv("ডামি ডেটা টেস্ট চালাতে বোতাম চাপুন",13,0xFFFFFFFF,false);testPanel.addView(tv("🧪 টেস্ট মোড",16,0xFFFFFFFF,true));testPanel.addView(testText);
  Button testB=new Button(this);testB.setText("একসাথে সব টেস্ট চালান");testB.setAllCaps(false);testB.setTextColor(0xFFFFFFFF);testB.setBackground(glass(16));testPanel.addView(testB);
  testB.setOnClickListener(v->runTests());
  // actions
  LinearLayout btns=new LinearLayout(this);LinearLayout.LayoutParams bp=new LinearLayout.LayoutParams(-1,-2);bp.topMargin=dp(14);btns.setLayoutParams(bp);
  imp=new Button(this);imp.setText("＋  ফাইল যোগ করুন");imp.setTextColor(0xFFFFFFFF);imp.setAllCaps(false);imp.setTextSize(15);
  drive=new Button(this);drive.setText("☁  Google Drive");drive.setTextColor(0xFFFFFFFF);drive.setAllCaps(false);drive.setTextSize(15);drive.setBackground(glass(16));
  LinearLayout.LayoutParams b1=new LinearLayout.LayoutParams(0,dp(52),1);b1.rightMargin=dp(8);btns.addView(imp,b1);
  btns.addView(drive,new LinearLayout.LayoutParams(0,dp(52),1));root.addView(btns);
  // stats glass strip
  LinearLayout strip=new LinearLayout(this);strip.setBackground(glass(18));strip.setPadding(dp(16),dp(12),dp(16),dp(12));strip.setGravity(Gravity.CENTER_VERTICAL);
  LinearLayout.LayoutParams sp=new LinearLayout.LayoutParams(-1,-2);sp.topMargin=dp(14);strip.setLayoutParams(sp);
  statFiles=tv("📁  —",14,0xFFFFFFFF,true);strip.addView(statFiles);
  status=tv("",13,0xCCFFFFFF,false);status.setGravity(Gravity.END);strip.addView(status,new LinearLayout.LayoutParams(0,-2,1));
  root.addView(strip);
  list=new ListView(this);list.setDivider(null);list.setDividerHeight(dp(10));list.setPadding(0,dp(14),0,0);list.setClipToPadding(false);
  ad=new ArrayAdapter<String>(this,0,rows){public View getView(int i,View v,ViewGroup p){
   LinearLayout c=new LinearLayout(MainActivity.this);c.setOrientation(LinearLayout.VERTICAL);c.setBackground(glass(20));c.setPadding(dp(16),dp(14),dp(16),dp(14));
   String[] parts=rows.get(i).split("\n",2);
   TextView h=tv(parts[0],15,0xFFFFFFFF,true);c.addView(h);
   if(parts.length>1){TextView b=tv(parts[1],13,0xD9FFFFFF,false);b.setPadding(0,dp(6),0,0);c.addView(b);}
   return c;}};
  list.setAdapter(ad);root.addView(list,new LinearLayout.LayoutParams(-1,dp(520)));
  updBtn=new Button(this);updBtn.setText("⬆ আপডেট চেক করুন  •  v"+VERSION);updBtn.setAllCaps(false);updBtn.setTextColor(0xFFFFFFFF);updBtn.setBackground(glass(16));
  LinearLayout.LayoutParams up=new LinearLayout.LayoutParams(-1,dp(48));up.topMargin=dp(12);root.addView(updBtn,up);
  updBtn.setOnClickListener(v->checkUpdate(true));
  // ---- foundation v1.0.0: Google login / Drive sync / licensing / OCR ----
  LinearLayout fnd=new LinearLayout(this);fnd.setOrientation(LinearLayout.VERTICAL);fnd.setBackground(glass(24));fnd.setPadding(dp(16),dp(14),dp(16),dp(14));
  LinearLayout.LayoutParams fp=new LinearLayout.LayoutParams(-1,-2);fp.topMargin=dp(12);root.addView(fnd,fp);
  fnd.addView(tv("👤 অ্যাকাউন্ট ও ভিত্তি (v1.0.0)",16,0xFFFFFFFF,true));
  fndStatus=tv("",13,0xD9FFFFFF,false);fnd.addView(fndStatus);
  LinearLayout fr1=new LinearLayout(this);fnd.addView(fr1);
  Button gBtn=actBtn(fr1,"Google Login");gBtn.setOnClickListener(v->googleLogin());
  Button dBtn=actBtn(fr1,"Drive Sync");dBtn.setOnClickListener(v->driveSync());
  LinearLayout fr2=new LinearLayout(this);fnd.addView(fr2);
  Button lBtn=actBtn(fr2,"লাইসেন্স সক্রিয় করুন");lBtn.setOnClickListener(v->licenseDialog());
  Button oBtn=actBtn(fr2,"OCR অবস্থা");oBtn.setOnClickListener(v->ocrStatus());
  refreshFoundation();
  root.addView(tv("ফাইল স্থায়ীভাবে অফলাইনে থাকে • male / female / general",11,0x99FFFFFF,false));
  sv.addView(root);setContentView(sv);applyTheme();
  ensureDummy();scan();checkUpdate(false);
  q.addTextChangedListener(new TextWatcher(){public void afterTextChanged(Editable e){search();}public void beforeTextChanged(CharSequence a,int b,int c,int d){}public void onTextChanged(CharSequence a,int b,int c,int d){}});
  imp.setOnClickListener(v->{Intent i=new Intent(Intent.ACTION_OPEN_DOCUMENT);i.addCategory(Intent.CATEGORY_OPENABLE);i.setType("*/*");i.putExtra(Intent.EXTRA_ALLOW_MULTIPLE,true);startActivityForResult(i,1);});
  drive.setOnClickListener(v->startActivity(new Intent(Intent.ACTION_VIEW,Uri.parse("https://drive.google.com"))));
  handleAuth(getIntent());
 }
 void saveUi(){getSharedPreferences("ui",0).edit().putInt("glassA",glassA).putInt("radiusAdd",radiusAdd).putInt("fontPct",fontPct).putInt("compact",compact).apply();}
 void slider(String label,int val,int max,java.util.function.IntConsumer fn){
  custPanel.addView(tv(label,13,0xFFFFFFFF,true));
  SeekBar sb=new SeekBar(this);sb.setMax(max);sb.setProgress(val);custPanel.addView(sb);
  sb.setOnSeekBarChangeListener(new SeekBar.OnSeekBarChangeListener(){
   public void onProgressChanged(SeekBar b,int pr,boolean u){if(u)fn.accept(pr);}
   public void onStartTrackingTouch(SeekBar b){}
   public void onStopTrackingTouch(SeekBar b){saveUi();recreate();}});}
 void buildCust(){
  custPanel.addView(tv("🎨 অ্যাকসেন্ট রঙ",13,0xFFFFFFFF,true));
  LinearLayout sw=new LinearLayout(this);sw.setPadding(0,dp(8),0,dp(8));
  int[] cols={0xFF8B5CF6,0xFF38BDF8,0xFFF472B6,0xFF34D399,0xFFF59E0B,0xFFEF4444};
  for(int c:cols){Button b=new Button(this);b.setBackground(grad(c,c,14));
   LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(0,dp(40),1);lp.leftMargin=dp(4);lp.rightMargin=dp(4);sw.addView(b,lp);
   b.setOnClickListener(v->{TH[theme][2]=c;getSharedPreferences("ui",0).edit().putInt("accent"+theme,c).apply();recreate();});}
  custPanel.addView(sw);
  int saved=getSharedPreferences("ui",0).getInt("accent"+theme,0);if(saved!=0)TH[theme][2]=saved;
  slider("🫧 Glass / Blur ঘনত্ব",glassA,120,v->glassA=v);
  slider("⬜ কোণার Radius",radiusAdd+10,30,v->radiusAdd=v-10);
  slider("🔤 Font Size",fontPct-70,70,v->fontPct=v+70);
  Button lay=new Button(this);lay.setText(compact==1?"▦ Layout: Compact (চাপ দিলে Comfortable)":"▦ Layout: Comfortable (চাপ দিলে Compact)");
  lay.setAllCaps(false);lay.setTextColor(0xFFFFFFFF);lay.setBackground(glass(14));custPanel.addView(lay);
  lay.setOnClickListener(v->{compact=compact==1?0:1;saveUi();recreate();});
  Button reset=new Button(this);reset.setText("↺ সব Default করুন");reset.setAllCaps(false);reset.setTextColor(0xFFFFFFFF);reset.setBackground(glass(14));
  LinearLayout.LayoutParams rp=new LinearLayout.LayoutParams(-1,dp(44));rp.topMargin=dp(8);custPanel.addView(reset,rp);
  reset.setOnClickListener(v->{getSharedPreferences("ui",0).edit().clear().apply();recreate();});
 }
 void buildThemes(){themeRow.removeAllViews();for(int i=0;i<THN.length;i++){final int idx=i;
  Button b=new Button(this);b.setText(THN[i]);b.setAllCaps(false);b.setTextSize(12);b.setTextColor(0xFFFFFFFF);
  b.setBackground(i==theme?grad(TH[i][2],TH[i][3],20):glass(20));b.setPadding(dp(10),dp(4),dp(10),dp(4));
  LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(0,dp(40),1);if(i>0)lp.leftMargin=dp(8);themeRow.addView(b,lp);
  b.setOnClickListener(v->{theme=idx;getSharedPreferences("ui",0).edit().putInt("theme",theme).apply();buildThemes();buildChips();applyTheme();});}}
 void buildChips(){chipRow.removeAllViews();String[] names={"সব","পুরুষ","মহিলা","সাধারণ"};String[] vals={"সব","male","female","general"};
  for(int i=0;i<names.length;i++){final String val=vals[i];Button b=new Button(this);b.setText(names[i]);b.setAllCaps(false);b.setTextSize(13);b.setTextColor(0xFFFFFFFF);
   b.setBackground(val.equals(sel)?grad(TH[theme][2],TH[theme][3],20):glass(20));
   LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(0,dp(42),1);if(i>0)lp.leftMargin=dp(8);chipRow.addView(b,lp);
   b.setOnClickListener(v->{sel=val;buildChips();search();});}}
 void applyTheme(){GradientDrawable bg=new GradientDrawable(GradientDrawable.Orientation.TL_BR,new int[]{TH[theme][0],TH[theme][1],TH[theme][0]});
  ((View)root.getParent()).setBackground(bg);imp.setBackground(grad(TH[theme][2],TH[theme][3],16));}
 File dir(String c){File f=new File(getFilesDir(),"data/"+c);f.mkdirs();return f;}
 void write(File f,String s){try{FileOutputStream o=new FileOutputStream(f);o.write(s.getBytes("UTF-8"));o.close();}catch(Exception e){}}
 void ensureDummy(){boolean empty=true;for(String c:cats)if(dir(c).list().length>0)empty=false;
  if(empty){write(new File(dir("male"),"sample_dummy.csv"),"name,father,mother,dob,voter_no,address\nডামি রহিম উদ্দিন,ডামি করিম,ডামি রহিমা,01/01/2000,12345,ডামি গ্রাম\nডামি সাকিব,ডামি করিম,ডামি রহিমা,02/02/2002,12346,ডামি গ্রাম\n");
   write(new File(dir("female"),"sample_dummy.csv"),"name,father,mother,dob,voter_no,address\nডামি ফাতেমা বেগম,ডামি হাসান,ডামি আয়েশা,03/03/2001,67890,ডামি গ্রাম\n");
   write(new File(dir("general"),"sample_dummy.txt"),"ডামি দলিল নম্বর 12345, মালিক ডামি রহিম উদ্দিন\n");}}
 String read(File f){try{ByteArrayOutputStream o=new ByteArrayOutputStream();FileInputStream i=new FileInputStream(f);byte[]b=new byte[8192];int n;while((n=i.read(b))>0)o.write(b,0,n);i.close();
  if(f.getName().toLowerCase().endsWith(".pdf"))return pdf(o.toByteArray());return o.toString("UTF-8");}catch(Exception e){return "";}}
 String pdf(byte[] data){StringBuilder out=new StringBuilder();String raw=new String(data,java.nio.charset.StandardCharsets.ISO_8859_1);
  Matcher m=Pattern.compile("(?s)stream\\r?\\n(.*?)endstream").matcher(raw);
  while(m.find()){byte[] chunk=m.group(1).getBytes(java.nio.charset.StandardCharsets.ISO_8859_1);String s;
   try{InflaterInputStream z=new InflaterInputStream(new ByteArrayInputStream(chunk));ByteArrayOutputStream o=new ByteArrayOutputStream();byte[]b=new byte[8192];int n;while((n=z.read(b))>0)o.write(b,0,n);s=o.toString("UTF-8");}
   catch(Exception e){s=m.group(1);}
   Matcher sm=Pattern.compile("\\((?:\\\\.|[^\\\\()])*\\)").matcher(s);
   while(sm.find()){String x=sm.group();out.append(x,1,x.length()-1).append(' ');}out.append('\n');}
  return out.length()>20?out.toString():raw;}
 void scan(){docs.clear();for(String c:cats){File[] fs=dir(c).listFiles();if(fs==null)continue;
   for(File f:fs){String n=f.getName().toLowerCase();if(!(n.endsWith(".pdf")||n.endsWith(".csv")||n.endsWith(".json")||n.endsWith(".txt")))continue;
    Doc d=new Doc();d.name=f.getName();d.cat=c;d.text=read(f);d.low=norm(d.name+" "+d.text);docs.add(d);}}
  statFiles.setText("📁  "+docs.size()+"টি ফাইল অফলাইনে");status.setText("");}
 String catBn(String c){return c.equals("male")?"👨 পুরুষ":c.equals("female")?"👩 মহিলা":"📄 সাধারণ";}
 void search(){rows.clear();long t0=System.currentTimeMillis();
  List<String> queries=new ArrayList<>();queries.add(q.getText().toString());
  if(fName!=null)for(EditText e:new EditText[]{fName,fFather,fMother,fDob,fNo,fKeyword,fDistrict,fUpazila,fUnion,fVillage})queries.add(e.getText().toString());
  boolean any=false;for(String x:queries)if(!x.trim().isEmpty())any=true;
  if(!any){status.setText("");ad.notifyDataSetChanged();return;}
  for(Doc d:docs){if(!sel.equals("সব")&&!sel.equals(d.cat))continue;boolean ok=true;String first="";
   for(String query:queries){if(query.trim().isEmpty())continue;if(first.isEmpty())first=norm(query.trim());
    for(String term:norm(query.trim()).split("\\\\s+"))if(!matchTerm(d.low,term))ok=false;}
   if(ok){int i=d.low.indexOf(first.split(" ")[0]);int a=Math.max(0,Math.min(i,d.text.length())-60);int b=Math.min(d.text.length(),a+280);
    rows.add(catBn(d.cat)+"  •  "+d.name+"\\n"+d.text.substring(a,b).replace("\\n"," "));}
   if(rows.size()>=500)break;}
  status.setText(rows.size()+"টি ফলাফল • "+(System.currentTimeMillis()-t0)+"ms");ad.notifyDataSetChanged();}
 boolean matchTerm(String low,String term){if(mode.equals("exact"))return low.contains(" "+term+" ")||low.contains(","+term+",")||low.contains(term+"\\n");
  if(low.contains(term))return true;if(!mode.equals("fuzzy"))return false;
  for(String w:low.split("[\\\\s,]+"))if(lev(w,term)<=Math.max(1,term.length()/4))return true;return false;}
 int lev(String a,String b){int[][]d=new int[a.length()+1][b.length()+1];for(int i=0;i<=a.length();i++)d[i][0]=i;for(int j=0;j<=b.length();j++)d[0][j]=j;
  for(int i=1;i<=a.length();i++)for(int j=1;j<=b.length();j++)d[i][j]=Math.min(Math.min(d[i-1][j]+1,d[i][j-1]+1),d[i-1][j-1]+(a.charAt(i-1)==b.charAt(j-1)?0:1));
  return d[a.length()][b.length()];}
 EditText field(LinearLayout parent,String hint){EditText e=new EditText(this);e.setHint(hint);e.setHintTextColor(0x99FFFFFF);e.setTextColor(0xFFFFFFFF);e.setTextSize(14);
  e.setBackground(glass(14));e.setPadding(dp(12),dp(10),dp(12),dp(10));e.setSingleLine(true);
  LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(-1,-2);lp.topMargin=dp(8);parent.addView(e,lp);
  e.addTextChangedListener(new TextWatcher(){public void afterTextChanged(Editable x){search();}public void beforeTextChanged(CharSequence a,int b,int c,int d){}public void onTextChanged(CharSequence a,int b,int c,int d){}});return e;}
 Button actBtn(LinearLayout parent,String t){Button b=new Button(this);b.setText(t);b.setAllCaps(false);b.setTextSize(11);b.setTextColor(0xFFFFFFFF);b.setBackground(glass(18));
  LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(0,dp(44),1);lp.leftMargin=dp(4);lp.rightMargin=dp(4);parent.addView(b,lp);return b;}
 LinearLayout panel(LinearLayout parent){LinearLayout l=new LinearLayout(this);l.setOrientation(LinearLayout.VERTICAL);l.setBackground(glass(24));l.setPadding(dp(16),dp(14),dp(16),dp(14));l.setVisibility(View.GONE);
  LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(-1,-2);lp.topMargin=dp(12);parent.addView(l,lp);return l;}
 void refreshPanels(){if(libText==null)return;StringBuilder sb=new StringBuilder();long sz=0;int rec=0;
  for(Doc d:docs){int lines=d.text.split("\\n").length;rec+=lines;sb.append("• ").append(d.name).append(" (").append(catBn(d.cat)).append(") — ").append(lines).append(" রেকর্ড\\n");}
  libText.setText(docs.isEmpty()?"কোনো ডকুমেন্ট ইনডেক্স করা নেই। ফাইল যোগ করুন।":sb.toString()+"মোট "+docs.size()+"টি ডকুমেন্ট • সম্পন্ন");
  statText.setText("মোট রেকর্ড: "+rec+"\\nইনডেক্সকৃত ফাইল: "+docs.size()+"\\nঅগ্রগতি: 100% সম্পন্ন\\nসংস্করণ: v"+VERSION);}
 void family(){String f=fFather.getText().toString().trim(),m=fMother.getText().toString().trim();
  if(f.isEmpty()&&m.isEmpty()){Toast.makeText(this,"পিতা ও মাতার নাম লিখুন",Toast.LENGTH_SHORT).show();return;}
  int n=0;for(Doc d:docs)if((f.isEmpty()||d.low.contains(norm(f)))&&(m.isEmpty()||d.low.contains(norm(m))))n++;
  new AlertDialog.Builder(this).setTitle("পরিবারের রেকর্ড").setMessage("একই পিতা-মাতার রেকর্ড "+n+"টি ফাইলে পাওয়া গেছে।").setPositiveButton("ঠিক আছে",null).show();}
 void exportCsv(){try{StringBuilder sb=new StringBuilder("\\uFEFFfile,category,text\\n");
   for(Doc d:docs)sb.append(d.name).append(",").append(d.cat).append(",\"").append(d.text.replace("\"","\"\"")).append("\"\\n");
   File out=new File(getCacheDir(),"export.csv");write(out,sb.toString());
   Intent i=new Intent(Intent.ACTION_SEND);i.setType("text/csv");
   i.putExtra(Intent.EXTRA_STREAM,Uri.parse("content://com.digitalcentre.datasearch.files/export.csv"));
   i.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);startActivity(Intent.createChooser(i,"CSV এক্সপোর্ট"));}
  catch(Exception e){Toast.makeText(this,"এক্সপোর্ট হয়নি",Toast.LENGTH_SHORT).show();}}
 void runTests(){String[][] t={{"বাংলা নাম","ডামি রহিম"},{"বাংলা ডিজিট","১২৩৪৫"},{"ইংরেজি ডিজিট","12345"},{"পিতার নাম","ডামি করিম"}};StringBuilder sb=new StringBuilder();
  for(String[] x:t){int n=0;for(Doc d:docs)if(d.low.contains(norm(x[1])))n++;sb.append(x[0]).append(" — ").append(n>0?"✓ পাস ("+n+")":"✗ ব্যর্থ").append("\\n");}
  testText.setText(sb.toString());}
 protected void onActivityResult(int req,int res,Intent data){super.onActivityResult(req,res,data);
  if(req!=1||res!=RESULT_OK||data==null)return;String target=sel.equals("সব")?"general":sel;
  List<Uri> uris=new ArrayList<>();if(data.getClipData()!=null){for(int i=0;i<data.getClipData().getItemCount();i++)uris.add(data.getClipData().getItemAt(i).getUri());}
  else if(data.getData()!=null)uris.add(data.getData());
  for(Uri u:uris){String name="file.txt";Cursor c=getContentResolver().query(u,null,null,null,null);
   if(c!=null&&c.moveToFirst()){int i=c.getColumnIndex(OpenableColumns.DISPLAY_NAME);if(i>=0)name=c.getString(i);c.close();}
   try{InputStream in=getContentResolver().openInputStream(u);FileOutputStream o=new FileOutputStream(new File(dir(target),name));
    byte[]b=new byte[8192];int n;while((n=in.read(b))>0)o.write(b,0,n);in.close();o.close();}catch(Exception e){}}
  scan();search();Toast.makeText(this,"ফাইল অফলাইনে সেভ হয়েছে ✓",Toast.LENGTH_SHORT).show();}

 // ---- foundation v1.0.0 ----
 static final String LICENSE_PUB_B64="MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEbunklMEfbuwH/fuKFyUgeRgD57TZnqaSvoyXpWJ4sXNPeHC9WJw3O2oAtVAFtcVbis6f/vXE0w+eOaJLYRAxLQ==";
 SharedPreferences fp(){return getSharedPreferences("foundation",0);}
 String b64url(byte[] b){return Base64.getUrlEncoder().withoutPadding().encodeToString(b);}
 void refreshFoundation(){if(fndStatus==null)return;String email=fp().getString("email","");
  long exp=fp().getLong("lic_expiry",0);String lic;
  if(exp>System.currentTimeMillis()/1000)lic="লাইসেন্স সক্রিয় ("+fp().getString("lic_plan","")+")";
  else{long first=fp().getLong("first_run",0);if(first==0){first=System.currentTimeMillis()/1000;fp().edit().putLong("first_run",first).apply();}
   long left=14-(System.currentTimeMillis()/1000-first)/86400;lic=left>0?("ট্রায়াল "+left+" দিন বাকি"):"ট্রায়াল শেষ";}
  fndStatus.setText("Google: "+(email.isEmpty()?"লগইন করা নেই":"✓ "+email)+"\n"+lic+" • OCR queue: "+ocrQueueCount()+"টি স্ক্যান ফাইল");}
 int ocrQueueCount(){int n=0;for(Doc d:docs)if(d.name.toLowerCase().endsWith(".pdf")&&d.text.trim().length()<20)n++;return n;}
 void ocrStatus(){new AlertDialog.Builder(this).setTitle("OCR (স্ক্যান PDF)")
  .setMessage(ocrQueueCount()+"টি স্ক্যান ফাইল OCR-এর অপেক্ষায়।\n\nপরিকল্পনা (OCR.md): Tesseract বাংলা+ইংরেজি (ben+eng) দিয়ে অফলাইন OCR; desktop-এ এখনই চলে, Android-এ পরের ধাপে on-device মডেল যোগ হবে। স্ক্যান PDF desktop অ্যাপে OCR করে .txt বানিয়ে এখানে যোগ করলেই সার্চ হবে।")
  .setPositiveButton("ঠিক আছে",null).show();}
 void googleLogin(){String cid=fp().getString("client_id","");
  if(cid.isEmpty()){EditText e=new EditText(this);e.setHint("xxxx.apps.googleusercontent.com");
   new AlertDialog.Builder(this).setTitle("Google Client ID").setMessage("Google Cloud Console থেকে OAuth Client ID বসান (SETUP.md দেখুন)। একবারই লাগবে।")
   .setView(e).setPositiveButton("সেভ ও লগইন",(d,w)->{fp().edit().putString("client_id",e.getText().toString().trim()).apply();googleLogin();})
   .setNegativeButton("পরে",null).show();return;}
  try{byte[] vb=new byte[32];new SecureRandom().nextBytes(vb);pkceVerifier=b64url(vb);
   fp().edit().putString("pkce",pkceVerifier).apply();
   String chal=b64url(MessageDigest.getInstance("SHA-256").digest(pkceVerifier.getBytes("UTF-8")));
   String url="https://accounts.google.com/o/oauth2/v2/auth?client_id="+URLEncoder.encode(cid,"UTF-8")
    +"&redirect_uri="+URLEncoder.encode("dcds://auth","UTF-8")+"&response_type=code"
    +"&scope="+URLEncoder.encode("openid email profile https://www.googleapis.com/auth/drive.readonly","UTF-8")
    +"&code_challenge="+chal+"&code_challenge_method=S256&access_type=offline&prompt=consent";
   startActivity(new Intent(Intent.ACTION_VIEW,Uri.parse(url)));
  }catch(Exception e){Toast.makeText(this,"লগইন শুরু হয়নি",Toast.LENGTH_SHORT).show();}}
 protected void onNewIntent(Intent i){super.onNewIntent(i);handleAuth(i);}
 void handleAuth(Intent i){if(i==null||i.getData()==null)return;Uri u=i.getData();
  if(!"dcds".equals(u.getScheme()))return;String code=u.getQueryParameter("code");if(code==null)return;
  Toast.makeText(this,"Google লগইন হচ্ছে…",Toast.LENGTH_SHORT).show();
  new Thread(()->{try{
   String body="client_id="+URLEncoder.encode(fp().getString("client_id",""),"UTF-8")
    +"&code="+URLEncoder.encode(code,"UTF-8")+"&code_verifier="+URLEncoder.encode(fp().getString("pkce",""),"UTF-8")
    +"&grant_type=authorization_code&redirect_uri="+URLEncoder.encode("dcds://auth","UTF-8");
   String j=httpPost("https://oauth2.googleapis.com/token",body,null);
   String access=jsonStr(j,"access_token"),refresh=jsonStr(j,"refresh_token");
   if(access.isEmpty())throw new Exception("no token");
   String ui=httpGet("https://openidconnect.googleapis.com/v1/userinfo",access);
   fp().edit().putString("access",access).putString("refresh",refresh)
    .putString("email",jsonStr(ui,"email")).putString("name",jsonStr(ui,"name")).apply();
   runOnUiThread(()->{refreshFoundation();Toast.makeText(this,"Google লগইন হয়েছে ✓",Toast.LENGTH_SHORT).show();});
  }catch(Exception e){runOnUiThread(()->Toast.makeText(this,"লগইন হয়নি: Client ID/redirect যাচাই করুন (SETUP.md)",Toast.LENGTH_LONG).show());}}).start();}
 String jsonStr(String j,String k){Matcher m=Pattern.compile("\""+k+"\"\\s*:\\s*\"([^\"]*)\"").matcher(j);return m.find()?m.group(1):"";}
 String httpGet(String url,String tok)throws Exception{HttpURLConnection c=(HttpURLConnection)new URL(url).openConnection();
  if(tok!=null)c.setRequestProperty("Authorization","Bearer "+tok);c.setConnectTimeout(10000);c.setReadTimeout(10000);
  BufferedReader r=new BufferedReader(new InputStreamReader(c.getInputStream(),"UTF-8"));StringBuilder sb=new StringBuilder();String l;
  while((l=r.readLine())!=null)sb.append(l);return sb.toString();}
 String httpPost(String url,String body,String tok)throws Exception{HttpURLConnection c=(HttpURLConnection)new URL(url).openConnection();
  c.setRequestMethod("POST");c.setDoOutput(true);c.setRequestProperty("Content-Type","application/x-www-form-urlencoded");
  if(tok!=null)c.setRequestProperty("Authorization","Bearer "+tok);
  c.getOutputStream().write(body.getBytes("UTF-8"));
  InputStream in=c.getResponseCode()<400?c.getInputStream():c.getErrorStream();
  BufferedReader r=new BufferedReader(new InputStreamReader(in,"UTF-8"));StringBuilder sb=new StringBuilder();String l;
  while((l=r.readLine())!=null)sb.append(l);return sb.toString();}
 void driveSync(){String tok=fp().getString("access","");
  if(tok.isEmpty()){Toast.makeText(this,"আগে Google Login করুন",Toast.LENGTH_SHORT).show();return;}
  Toast.makeText(this,"Drive Sync চলছে…",Toast.LENGTH_LONG).show();
  new Thread(()->{try{
   String q=URLEncoder.encode("trashed=false and (mimeType='application/pdf' or mimeType='text/csv' or mimeType='application/json' or mimeType='text/plain')","UTF-8");
   String j=httpGet("https://www.googleapis.com/drive/v3/files?q="+q+"&fields=files(id,name,size)&pageSize=100",tok);
   Matcher m=Pattern.compile("\"id\"\\s*:\\s*\"([^\"]+)\"[^}]*?\"name\"\\s*:\\s*\"([^\"]+)\"").matcher(j);
   int dl=0,skip=0;String target=sel.equals("সব")?"general":sel;
   while(m.find()){File dst=new File(dir(target),new File(m.group(2)).getName());
    if(dst.exists()){skip++;continue;}
    HttpURLConnection c=(HttpURLConnection)new URL("https://www.googleapis.com/drive/v3/files/"+m.group(1)+"?alt=media").openConnection();
    c.setRequestProperty("Authorization","Bearer "+tok);
    InputStream in=c.getInputStream();FileOutputStream o=new FileOutputStream(dst);byte[]b=new byte[16384];int n;
    while((n=in.read(b))>0)o.write(b,0,n);in.close();o.close();dl++;}
   final int fdl=dl,fskip=skip;
   runOnUiThread(()->{scan();refreshFoundation();Toast.makeText(this,"Drive Sync ✓ নতুন "+fdl+"টি, আগেই ছিল "+fskip+"টি",Toast.LENGTH_LONG).show();});
  }catch(Exception e){runOnUiThread(()->Toast.makeText(this,"Drive Sync হয়নি: আবার লগইন করে চেষ্টা করুন",Toast.LENGTH_LONG).show());}}).start();}
 boolean verifyLicense(String key){try{String[] parts=key.trim().split("\\.");if(parts.length!=2)return false;
   byte[] payload=Base64.getUrlDecoder().decode(parts[0]);
   byte[] sig=Base64.getUrlDecoder().decode(parts[1]);
   PublicKey pub=KeyFactory.getInstance("EC").generatePublic(new X509EncodedKeySpec(Base64.getDecoder().decode(LICENSE_PUB_B64)));
   Signature v=Signature.getInstance("SHA256withECDSA");v.initVerify(pub);v.update(payload);
   if(!v.verify(sig))return false;
   String[] f=new String(payload,"UTF-8").split("\\|");if(f.length<3)return false;
   long exp=Long.parseLong(f[2]);if(exp<=System.currentTimeMillis()/1000)return false;
   fp().edit().putString("lic_key",key.trim()).putString("lic_email",f[0]).putString("lic_plan",f[1]).putLong("lic_expiry",exp).apply();
   return true;}catch(Exception e){return false;}}
 void licenseDialog(){EditText e=new EditText(this);e.setHint("Digital Centre Tools থেকে পাওয়া লাইসেন্স কী");
  new AlertDialog.Builder(this).setTitle("লাইসেন্স সক্রিয় করুন").setView(e)
  .setPositiveButton("সক্রিয় করুন",(d,w)->{boolean ok=verifyLicense(e.getText().toString());
   Toast.makeText(this,ok?"লাইসেন্স সক্রিয় ✓":"কী সঠিক নয় বা মেয়াদ শেষ",Toast.LENGTH_LONG).show();refreshFoundation();})
  .setNegativeButton("পরে",null).show();}
 // ---- auto update (GitHub Releases) ----
 boolean newer(String tag){try{String[]a=tag.replace("v","").trim().split("\\."),b=VERSION.split("\\.");
  for(int i=0;i<3;i++){int x=i<a.length?Integer.parseInt(a[i].replaceAll("[^0-9]","")):0,y=Integer.parseInt(b[i]);
   if(x!=y)return x>y;}return false;}catch(Exception e){return false;}}
 void checkUpdate(boolean manual){new Thread(()->{try{
   HttpURLConnection c=(HttpURLConnection)new URL(UPDATE_API).openConnection();
   c.setRequestProperty("Accept","application/vnd.github+json");c.setConnectTimeout(8000);c.setReadTimeout(8000);
   if(c.getResponseCode()!=200){if(manual)runOnUiThread(()->Toast.makeText(this,"আপডেট সার্ভারে পৌঁছানো যায়নি",Toast.LENGTH_SHORT).show());return;}
   BufferedReader r=new BufferedReader(new InputStreamReader(c.getInputStream(),"UTF-8"));StringBuilder sb=new StringBuilder();String l;
   while((l=r.readLine())!=null)sb.append(l);String j=sb.toString();
   Matcher tm=Pattern.compile("\"tag_name\"\\s*:\\s*\"([^\"]+)\"").matcher(j);String tag=tm.find()?tm.group(1):"";
   Matcher am=Pattern.compile("\"browser_download_url\"\\s*:\\s*\"([^\"]+\\.apk)\"").matcher(j);String url=am.find()?am.group(1):"";
   if(newer(tag)&&!url.isEmpty())runOnUiThread(()->new AlertDialog.Builder(this)
     .setTitle("নতুন আপডেট "+tag).setMessage("নতুন সংস্করণ এসেছে। এখনই ডাউনলোড করে ইনস্টল করবেন? ডেটা অফলাইনে নিরাপদ থাকবে।")
     .setPositiveButton("আপডেট করুন",(d,w)->downloadUpdate(url)).setNegativeButton("পরে",null).show());
   else if(manual)runOnUiThread(()->Toast.makeText(this,"আপনি সর্বশেষ সংস্করণে আছেন ✓ v"+VERSION,Toast.LENGTH_SHORT).show());
  }catch(Exception e){if(manual)runOnUiThread(()->Toast.makeText(this,"আপডেট চেক হয়নি: ইন্টারনেট দেখুন",Toast.LENGTH_SHORT).show());}}).start();}
 void downloadUpdate(String url){Toast.makeText(this,"আপডেট ডাউনলোড হচ্ছে…",Toast.LENGTH_LONG).show();
  new Thread(()->{try{File out=new File(getCacheDir(),"update.apk");
   HttpURLConnection c=(HttpURLConnection)new URL(url).openConnection();c.setInstanceFollowRedirects(true);
   InputStream in=c.getInputStream();FileOutputStream o=new FileOutputStream(out);byte[]b=new byte[16384];int n;
   while((n=in.read(b))>0)o.write(b,0,n);in.close();o.close();
   runOnUiThread(()->{Intent i=new Intent(Intent.ACTION_VIEW);
    i.setDataAndType(Uri.parse("content://com.digitalcentre.datasearch.files/update.apk"),"application/vnd.android.package-archive");
    i.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION|Intent.FLAG_ACTIVITY_NEW_TASK);startActivity(i);});
  }catch(Exception e){runOnUiThread(()->Toast.makeText(this,"ডাউনলোড হয়নি, আবার চেষ্টা করুন",Toast.LENGTH_LONG).show());}}).start();}
}
