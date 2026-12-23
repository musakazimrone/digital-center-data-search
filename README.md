# Digital Center Data Search

## v1.0.0 Foundation (2026-12-23)
মূল ভিত্তি থেকে নতুন শুরু। Google Login (OAuth PKCE), Google Drive Sync (অফলাইন স্থায়ী), ECDSA লাইসেন্স + ১৪ দিন ট্রায়াল, OCR queue + desktop Tesseract (বাংলা+ইংরেজি)। সেটআপ: SETUP.md, OCR পরিকল্পনা: OCR.md।

Digital Centre Tools-এর অফলাইন ডেটা সার্চ অ্যাপ (v1 core)।

## Windows EXE
`DigitalCenterDataSearch.exe` চালালে ব্রাউজারে অ্যাপ খুলবে। EXE-র পাশে `data/male`, `data/female`, `data/general` ফোল্ডার তৈরি হবে। PDF/CSV/JSON/TXT ফাইল Upload করুন বা সরাসরি ফোল্ডারে কপি করে "আবার Index করুন" চাপুন। ফাইল স্থায়ীভাবে অফলাইনে থাকে। 32-bit, Windows 7-এর জন্য Go 1.20 দিয়ে বানানো, হালকা।
Google Drive: Drive থেকে ফাইল ডাউনলোড করে Upload/কপি করলেই অফলাইনে খোঁজা যাবে।

## Android APK
`DigitalCenterDataSearch.apk` ইনস্টল করুন (Android 5.0+)। "ফাইল যোগ করুন" দিয়ে PDF/CSV/JSON/TXT যোগ করুন, ফাইল অ্যাপের ভেতরে স্থায়ীভাবে সেভ থাকে, অফলাইনে সার্চ হয়। "Google Drive" বোতামে Drive খোলে, সেখান থেকে ডাউনলোড করে যোগ করুন।

## সার্চ
নাম, দলিল নম্বর, যেকোনো শব্দ; বাংলা ও ইংরেজি সংখ্যা দুইটাই মেলে (১২৩ = 123)। male/female/general ফিল্টার আছে।

## সীমা (সৎভাবে)
- স্ক্যান করা ছবির PDF-এ OCR নেই, শুধু টেক্সট-ওয়ালা PDF খোঁজা যাবে।
- Google login দিয়ে সরাসরি Drive sync আর লাইসেন্স/বিক্রির ব্যবস্থা এই v1 বাইনারিতে নেই; Antigravity-তে বানানো পূর্ণ সোর্স থেকে পরের সংস্করণে যোগ করতে হবে।
- APK debug key দিয়ে সাইন করা; বিক্রির আগে নিজের release key লাগবে।
- ডামি ডেটা দিয়ে টেস্ট করা; আসল ভোটার ডেটা ব্যবহার হয়নি।

## v3.0.0 (2026-12-23)
ওয়েবসাইটের সব ফিচার/UI: অনুসন্ধান/ডকুমেন্ট লাইব্রেরি/ইনডেক্স স্ট্যাটাস/টেস্ট মোড ট্যাব, এলাকা (জেলা/উপজেলা/ইউনিয়ন/গ্রাম) + নাম/জন্মতারিখ/পিতা/মাতা/ভোটার-দলিল নম্বর/কি-ওয়ার্ড ফিল্টার, আংশিক/হুবহু/বানান-সহনশীল মোড, ফলাফল সংখ্যা+ms, পরিবারের রেকর্ড, মূল ফাইল খোলা, CSV/JSON এক্সপোর্ট, ড্র্যাগ-ড্রপ আপলোড (desktop), লাইব্রেরি তালিকা/মুছুন, স্ট্যাটাস/প্রাইভেসি, emerald glass premium UI, database+magnifier লোগো। অটো-আপডেট: github.com/musakazimroni/digital-center-data-search Releases (repo/release তৈরি বাকি — GitHub App অনুমতি লাগবে)।
