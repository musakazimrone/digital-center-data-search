# OCR Plan — Digital Center Data Search

## সমস্যা
স্ক্যান করা PDF/ছবিতে টেক্সট থাকে না, তাই নাম/নম্বর সার্চে আসে না।

## এখন যা চলে (v1.0.0, desktop)
- টেক্সট-ছাড়া PDF ও PNG/JPG ছবি স্বয়ংক্রিয়ভাবে **OCR queue**-তে আসে (`/api/ocr/queue`, `/account` পেজে সংখ্যা দেখায়)।
- **OCR চালান** বোতাম: PDF → `pdftoppm` দিয়ে পৃষ্ঠা ছবি (200 DPI, প্রথম ২০ পৃষ্ঠা) → **Tesseract `ben+eng`** → পাশে `ocr_<নাম>.txt` সেভ → স্বয়ংক্রিয় re-index, তারপর সার্চে আসে। মূল ফাইল অপরিবর্তিত থাকে।
- দরকারি ফ্রি টুল: Tesseract OCR (বাংলা ভাষা প্যাকসহ) + Poppler (`pdftoppm`)।
  - Windows: Tesseract installer (UB Mannheim) ইনস্টল করে বাংলা ভাষা টিক দিন; Poppler for Windows নামিয়ে PATH-এ যোগ করুন।
  - Linux: `apt install tesseract-ocr tesseract-ocr-ben poppler-utils`

## পরের ধাপ
1. Android on-device OCR (ML Kit Text Recognition, বাংলা) — APK সাইজ/লাইসেন্স যাচাই করে।
2. বড় PDF-এর জন্য background queue + অগ্রগতি বার, পৃষ্ঠা-ভিত্তিক ফলাফল (কোন পৃষ্ঠায় মিলেছে)।
3. OCR টেক্সটে বাংলা সংখ্যা/নামের ভুল সংশোধনের dictionary।
4. Drive sync-এর পর নতুন স্ক্যান ফাইলে স্বয়ংক্রিয় OCR (ঐচ্ছিক সেটিং)।
