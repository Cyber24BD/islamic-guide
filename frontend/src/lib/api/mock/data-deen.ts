// Static mock datasets for hadith, duas, worship, prayer, calendar.

export interface MockCollection {
  id: string;
  nameBn: string;
  nameAr: string;
  authorBn: string;
  descriptionBn: string;
  hadithCount: number;
  bookCount: number;
  bundled: boolean;
  packId: string;
}

export const collections: MockCollection[] = [
  {
    id: "bukhari", nameBn: "সহিহ বুখারি", nameAr: "صحيح البخاري", authorBn: "ইমাম মুহাম্মদ ইবনে ইসমাইল বুখারি (রহ.)",
    descriptionBn: "হাদিসের সর্বাধিক বিশুদ্ধ সংকলন; নবীজি (সা.)-এর বাণী ও আমল সংরক্ষিত।",
    hadithCount: 7563, bookCount: 97, bundled: true, packId: "hadith-bukhari",
  },
  {
    id: "muslim", nameBn: "সহিহ মুসলিম", nameAr: "صحيح مسلم", authorBn: "ইমাম মুসলিম ইবনে হাজ্জাজ (রহ.)",
    descriptionBn: "সহিহ বুখারির পর সর্বাধিক বিশুদ্ধ হাদিস সংকলন।",
    hadithCount: 7459, bookCount: 56, bundled: false, packId: "hadith-muslim",
  },
  {
    id: "nawawi", nameBn: "ইমাম নববীর চল্লিশ হাদিস", nameAr: "الأربعون النووية", authorBn: "ইমাম ইয়াহইয়া নববী (রহ.)",
    descriptionBn: "দ্বীনের মূলনীতি সংবলিত চল্লিশটি গুরুত্বপূর্ণ হাদিসের সংকলন।",
    hadithCount: 42, bookCount: 1, bundled: false, packId: "hadith-nawawi",
  },
];

export interface MockBook {
  collectionId: string;
  bookNumber: number;
  nameBn: string;
  nameEn: string;
  hadithCount: number;
}

export const books: MockBook[] = [
  { collectionId: "bukhari", bookNumber: 1, nameBn: "ওহি নাযিলের সূচনা", nameEn: "Revelation", hadithCount: 3 },
  { collectionId: "bukhari", bookNumber: 2, nameBn: "ঈমান", nameEn: "Faith", hadithCount: 10 },
  { collectionId: "bukhari", bookNumber: 3, nameBn: "জ্ঞান", nameEn: "Knowledge", hadithCount: 15 },
  { collectionId: "bukhari", bookNumber: 4, nameBn: "ওজু", nameEn: "Ablutions", hadithCount: 20 },
  { collectionId: "bukhari", bookNumber: 10, nameBn: "আযান", nameEn: "Call to Prayers", hadithCount: 30 },
  { collectionId: "bukhari", bookNumber: 66, nameBn: "কুরআনের ফজিলত", nameEn: "Virtues of the Quran", hadithCount: 12 },
  { collectionId: "bukhari", bookNumber: 78, nameBn: "আদব", nameEn: "Good Manners", hadithCount: 40 },
  { collectionId: "bukhari", bookNumber: 97, nameBn: "তাওহিদ", nameEn: "Oneness of Allah", hadithCount: 25 },
];

export interface MockHadith {
  collectionId: string;
  collectionName: string;
  hadithNumber: string;
  arabicNumber: string;
  bookNumber: number;
  bookNameBn: string;
  textAr: string;
  textBn: string;
  grade: string;
  reference: string;
}

const h = (
  number: string, bookNumber: number, textAr: string, textBn: string,
): MockHadith => {
  const bk = books.find((b) => b.collectionId === "bukhari" && b.bookNumber === bookNumber);
  const n = Number(number).toLocaleString("bn-BD", { useGrouping: false });
  return {
    collectionId: "bukhari", collectionName: "সহিহ বুখারি", hadithNumber: number,
    arabicNumber: number, bookNumber, bookNameBn: bk?.nameBn ?? "সহিহ বুখারি",
    textAr, textBn, grade: "সহিহ", reference: `সহিহ বুখারি ${n}`,
  };
};

export const bukhariHadiths: MockHadith[] = [
  h("1", 1, "إِنَّمَا الْأَعْمَالُ بِالنِّيَّاتِ وَإِنَّمَا لِكُلِّ امْرِئٍ مَا نَوَى", "নিশ্চয়ই আমলসমূহ নিয়তের উপর নির্ভরশীল এবং প্রত্যেক ব্যক্তি তাই পাবে যা সে নিয়ত করেছে।"),
  h("8", 2, "بُنِيَ الْإِسْلَامُ عَلَى خَمْسٍ: شَهَادَةِ أَنْ لَا إِلَهَ إِلَّا اللَّهُ وَأَنَّ مُحَمَّدًا رَسُولُ اللَّهِ وَإِقَامِ الصَّلَاةِ وَإِيتَاءِ الزَّكَاةِ وَالْحَجِّ وَصَوْمِ رَمَضَانَ", "ইসলামের ভিত্তি পাঁচটি: আল্লাহ ছাড়া কোনো ইলাহ নেই ও মুহাম্মদ (সা.) আল্লাহর রাসূল—এই সাক্ষ্য দেওয়া, নামাজ প্রতিষ্ঠা করা, যাকাত দেওয়া, হজ করা এবং রমজানের রোজা রাখা।"),
  h("10", 2, "الْمُسْلِمُ مَنْ سَلِمَ الْمُسْلِمُونَ مِنْ لِسَانِهِ وَيَدِهِ", "প্রকৃত মুসলিম সেই ব্যক্তি, যার জিহ্বা ও হাত থেকে অন্য মুসলিমরা নিরাপদ থাকে।"),
  h("13", 2, "لَا يُؤْمِنُ أَحَدُكُمْ حَتَّى يُحِبَّ لِأَخِيهِ مَا يُحِبُّ لِنَفْسِهِ", "তোমাদের কেউ ততক্ষণ পূর্ণ মুমিন হতে পারবে না, যতক্ষণ না সে তার ভাইয়ের জন্য তা-ই পছন্দ করে যা সে নিজের জন্য পছন্দ করে।"),
  h("52", 3, "مَنْ يُرِدِ اللَّهُ بِهِ خَيْرًا يُفَقِّهْهُ فِي الدِّينِ", "আল্লাহ যার কল্যাণ চান, তাকে দ্বীনের গভীর জ্ঞান দান করেন।"),
  h("110", 3, "مَنْ كَذَبَ عَلَيَّ مُتَعَمِّدًا فَلْيَتَبَوَّأْ مَقْعَدَهُ مِنَ النَّارِ", "যে ব্যক্তি ইচ্ছাকৃতভাবে আমার নামে মিথ্যা বলে, সে যেন জাহান্নামে তার আবাসস্থল তৈরি করে নেয়।"),
  h("5027", 66, "خَيْرُكُمْ مَنْ تَعَلَّمَ الْقُرْآنَ وَعَلَّمَهُ", "তোমাদের মধ্যে সর্বোত্তম সেই ব্যক্তি, যে কুরআন শেখে এবং অন্যকে শেখায়।"),
  h("6018", 78, "مَنْ كَانَ يُؤْمِنُ بِاللَّهِ وَالْيَوْمِ الْآخِرِ فَلْيَقُلْ خَيْرًا أَوْ لِيَصْمُتْ", "যে ব্যক্তি আল্লাহ ও শেষ দিবসে বিশ্বাস করে, সে যেন ভালো কথা বলে অথবা চুপ থাকে।"),
  h("7373", 97, "كَلِمَتَانِ خَفِيفَتَانِ عَلَى اللِّسَانِ ثَقِيلَتَانِ فِي الْمِيزَانِ", "দুটি বাক্য জিহ্বার জন্য সহজ, কিন্তু আমলের পাল্লায় অত্যন্ত ভারী: সুবহানাল্লাহি ওয়া বিহামদিহি, সুবহানাল্লাহিল আযিম।"),
];

export function hadithsForCollection(collectionId: string): MockHadith[] {
  if (collectionId === "bukhari") return bukhariHadiths;
  const col = collections.find((c) => c.id === collectionId);
  if (!col) return [];
  return [
    {
      collectionId, collectionName: col.nameBn, hadithNumber: "1", arabicNumber: "1",
      bookNumber: 1, bookNameBn: col.id === "nawawi" ? "চল্লিশ হাদিস" : col.nameBn,
      textAr: "إِنَّمَا الْأَعْمَالُ بِالنِّيَّاتِ", textBn: "নিশ্চয়ই আমলসমূহ নিয়তের উপর নির্ভরশীল।",
      grade: "সহিহ", reference: `${col.nameBn} ১`,
    },
  ];
}

export const translations = [
  { id: "bn-default", nameBn: "বাংলা অনুবাদ (ডিফল্ট)", author: "ইসলামিক ফাউন্ডেশন", language: "bn", source: "bundled", license: "CC BY", isDefault: true },
  { id: "bn-zohorul", nameBn: "তাফসিরে যোহরুল কুরআন", author: "মাওলানা যোহরুল হক", language: "bn", source: "optional", license: "মুক্ত লাইসেন্স", isDefault: false },
];

export interface MockDua {
  id: number;
  categoryId: number;
  categoryTitleBn: string;
  titleBn: string;
  textAr: string;
  transliterationBn: string;
  meaningBn: string;
  referenceBn: string;
  repeatCount: number;
  isDaily: boolean;
  dailySlot: string;
  sortOrder: number;
}

export const duaCategories = [
  { id: 1, slug: "daily", titleBn: "দৈনিক দুআ ও আযকার", descriptionBn: "সকাল-সন্ধ্যা ও দৈনন্দিন গুরুত্বপূর্ণ দুআ", sortOrder: 1, icon: "sun", duaCount: 4 },
  { id: 2, slug: "sleep", titleBn: "ঘুম ও জাগরণ", descriptionBn: "ঘুমানোর ও ঘুম থেকে ওঠার দুআ", sortOrder: 2, icon: "moon", duaCount: 2 },
  { id: 3, slug: "food", titleBn: "খাবার", descriptionBn: "খাবার শুরু ও শেষের দুআ", sortOrder: 3, icon: "utensils", duaCount: 1 },
  { id: 4, slug: "travel", titleBn: "সফর", descriptionBn: "যানবাহনে আরোহণ ও সফরের দুআ", sortOrder: 4, icon: "compass", duaCount: 2 },
  { id: 5, slug: "distress", titleBn: "বিপদ ও আরোগ্য", descriptionBn: "দুশ্চিন্তা, বিপদ ও রোগমুক্তির দুআ", sortOrder: 5, icon: "heart", duaCount: 3 },
  { id: 6, slug: "forgiveness", titleBn: "ক্ষমা প্রার্থনা", descriptionBn: "গুনাহ মাফ ও তাওবার দুআ", sortOrder: 6, icon: "sparkles", duaCount: 2 },
];

const d = (
  id: number, categoryId: number, titleBn: string, textAr: string, transliterationBn: string,
  meaningBn: string, referenceBn: string, repeatCount = 1, isDaily = false, dailySlot = "", sortOrder = 10,
): MockDua => ({
  id, categoryId, categoryTitleBn: duaCategories.find((c) => c.id === categoryId)?.titleBn ?? "",
  titleBn, textAr, transliterationBn, meaningBn, referenceBn, repeatCount, isDaily, dailySlot, sortOrder,
});

export const duas: MockDua[] = [
  d(1, 1, "সকালের আযকার", "اللَّهُمَّ بِكَ أَصْبَحْنَا وَبِكَ أَمْسَيْنَا وَبِكَ نَحْيَا وَبِكَ نَمُوتُ وَإِلَيْكَ الْمَصِيرُ", "আল্লাহুম্মা বিকা আসবাহনা ওয়া বিকা আমসাইনা ওয়া বিকা নাহইয়া ওয়া বিকা নামুতু ওয়া ইলাইকা আল-মাসির", "হে আল্লাহ! আপনার সাহায্যেই আমরা সকালে উপনীত হই, সন্ধ্যায় উপনীত হই, জীবিত থাকি ও মৃত্যুবরণ করি এবং আপনার কাছেই প্রত্যাবর্তন।", "তিরমিজি ৩৩৯১", 1, true, "morning", 10),
  d(2, 1, "সন্ধ্যার আযকার", "اللَّهُمَّ بِكَ أَمْسَيْنَا وَبِكَ أَصْبَحْنَا وَبِكَ نَحْيَا وَبِكَ نَمُوتُ وَإِلَيْكَ الْمَصِيرُ", "আল্লাহুম্মা বিকা আমসাইনা ওয়া বিকা আসবাহনা ওয়া বিকা নাহইয়া ওয়া বিকা নামুতু ওয়া ইলাইকা আল-মাসির", "হে আল্লাহ! আপনার সাহায্যেই আমরা সন্ধ্যায় উপনীত হই, সকালে উপনীত হই, জীবিত থাকি ও মৃত্যুবরণ করি এবং আপনার কাছেই প্রত্যাবর্তন।", "তিরমিজি ৩৩৯১", 1, true, "evening", 20),
  d(3, 1, "সাইয়্যিদুল ইস্তিগফার", "اللَّهُمَّ أَنْتَ رَبِّي لَا إِلَهَ إِلَّا أَنْتَ خَلَقْتَنِي وَأَنَا عَبْدُكَ وَأَنَا عَلَى عَهْدِكَ وَوَعْدِكَ مَا اسْتَطَعْتُ أَعُوذُ بِكَ مِنْ شَرِّ مَا صَنَعْتُ أَبُوءُ لَكَ بِنِعْمَتِكَ عَلَيَّ وَأَبُوءُ بِذَنْبِي فَاغْفِرْ لِي فَإِنَّهُ لَا يَغْفِرُ الذُّنُوبَ إِلَّا أَنْتَ", "আল্লাহুম্মা আনতা রাব্বি লা ইলাহা ইল্লা আনতা, খালাকতানি ওয়া আনা আবদুকা, ওয়া আনা আলা আহদিকা ওয়া ওয়াদিকা মাসতাতাতু, আউযুবিকা মিন শাররি মা সানাতু, আবুউ লাকা বিনিমাতিকা আলাইয়্যা ওয়া আবুউ বিজাম্বি ফাগফিরলি ফাইন্নাহু লা ইয়াগফিরুজ জুনুবা ইল্লা আনতা", "হে আল্লাহ! আপনি আমার রব, আপনি ছাড়া কোনো ইলাহ নেই। আপনি আমাকে সৃষ্টি করেছেন, আমি আপনার বান্দা। সামর্থ্য অনুযায়ী আপনার অঙ্গীকারে দৃঢ় আছি। আমার কৃতকর্মের অনিষ্ট থেকে আপনার আশ্রয় চাই। আপনার নিয়ামত ও আমার গুনাহ স্বীকার করছি; আমাকে ক্ষমা করুন, আপনি ছাড়া কেউ গুনাহ ক্ষমা করতে পারে না।", "বুখারি ৬৩০৬", 1, true, "morning", 30),
  d(4, 1, "সন্ধ্যার আশ্রয়ের দুআ", "أَعُوذُ بِكَلِمَاتِ اللَّهِ التَّامَّاتِ مِنْ شَرِّ مَا خَلَقَ", "আউযু বিকালিমাতিল্লাহিত তাম্মাতি মিন শাররি মা খালাক", "আমি আল্লাহর পরিপূর্ণ বাক্যসমূহের আশ্রয় নিচ্ছি তিনি যা সৃষ্টি করেছেন তার অনিষ্ট থেকে।", "মুসলিম ২৭০৮", 3, true, "evening", 40),
  d(5, 6, "দুনিয়া ও আখিরাতের কল্যাণের দুআ", "رَبَّنَا آتِنَا فِي الدُّنْيَا حَسَنَةً وَفِي الْآخِرَةِ حَسَنَةً وَقِنَا عَذَابَ النَّارِ", "রাব্বানা আতিনা ফিদ দুনইয়া হাসানাতাও ওয়া ফিল আখিরাতি হাসানাতাও ওয়া কিনা আযাবান নার", "হে আমাদের রব! আমাদের দুনিয়াতে কল্যাণ দিন, আখিরাতেও কল্যাণ দিন এবং জাহান্নামের আযাব থেকে রক্ষা করুন।", "বাকারাহ ২০১", 1, false, "", 50),
  d(6, 5, "ইউনুস (আ.)-এর দুআ", "لَا إِلَهَ إِلَّا أَنْتَ سُبْحَانَكَ إِنِّي كُنْتُ مِنَ الظَّالِمِينَ", "লা ইলাহা ইল্লা আনতা সুবহানাকা ইন্নি কুনতু মিনায যালিমিন", "আপনি ছাড়া কোনো ইলাহ নেই; আপনি পবিত্র মহান; নিশ্চয়ই আমি অপরাধীদের অন্তর্ভুক্ত।", "আম্বিয়া ৮৭", 1, false, "", 60),
  d(7, 2, "ঘুমানোর দুআ", "بِاسْمِكَ اللَّهُمَّ أَمُوتُ وَأَحْيَا", "বিসমিকা আল্লাহুম্মা আমুতু ওয়া আহইয়া", "হে আল্লাহ! আপনার নামেই আমি মৃত্যুবরণ করি (ঘুমাই) এবং জীবিত হই (জাগ্রত হই)।", "বুখারি ৬৩২৪", 1, false, "", 70),
  d(8, 2, "ঘুম থেকে জাগার দুআ", "الْحَمْدُ لِلَّهِ الَّذِي أَحْيَانَا بَعْدَ مَا أَمَاتَنَا وَإِلَيْهِ النُّشُورُ", "আলহামদু লিল্লাহিল্লাযি আহইয়ানা বা'দা মা আমাতানা ওয়া ইলাইহিন নুশুর", "সমস্ত প্রশংসা আল্লাহর, যিনি মৃত্যুর (ঘুমের) পর আমাদের জীবিত করেছেন এবং তাঁরই কাছে পুনরুত্থান।", "বুখারি ৬৩১২", 1, false, "", 80),
  d(9, 3, "খাবার শুরুর দুআ", "بِسْمِ اللَّهِ وَعَلَى بَرَكَةِ اللَّهِ", "বিসমিল্লাহি ওয়া আলা বারাকাতিল্লাহ", "আল্লাহর নামে এবং আল্লাহর বরকতের উপর (শুরু করছি)।", "আবু দাউদ ৩৭৬৭", 1, false, "", 90),
  d(10, 4, "যানবাহনে আরোহণের দুআ", "سُبْحَانَ الَّذِي سَخَّرَ لَنَا هَذَا وَمَا كُنَّا لَهُ مُقْرِنِينَ وَإِنَّا إِلَى رَبِّنَا لَمُنْقَلِبُونَ", "সুবহানাল্লাযি সাখখারা লানা হাযা ওয়ামা কুন্না লাহু মুকরিনিন ওয়া ইন্না ইলা রাব্বিনা লামুনকালিবুন", "পবিত্র মহান তিনি, যিনি এটিকে আমাদের অধীন করে দিয়েছেন; অন্যথায় আমরা এটিকে বশ করতে সক্ষম ছিলাম না। নিশ্চয়ই আমরা আমাদের রবের কাছে প্রত্যাবর্তনকারী।", "যুখরুফ ১৩-১৪; মুসলিম ১৩৪২", 1, false, "", 100),
  d(11, 5, "আল্লাহই যথেষ্ট", "حَسْبُنَا اللَّهُ وَنِعْمَ الْوَكِيلُ", "হাসবুনাল্লাহু ওয়া নি'মাল ওয়াকিল", "আল্লাহই আমাদের জন্য যথেষ্ট এবং তিনিই উত্তম কর্মবিধায়ক।", "আলে ইমরান ১৭৩", 1, false, "", 110),
  d(12, 6, "গুনাহ ও বাড়াবাড়ির ক্ষমার দুআ", "رَبَّنَا اغْفِرْ لَنَا ذُنُوبَنَا وَإِسْرَافَنَا فِي أَمْرِنَا وَثَبِّتْ أَقْدَامَنَا وَانْصُرْنَا عَلَى الْقَوْمِ الْكَافِرِينَ", "রাব্বানাগফির লানা যুনুবানা ওয়া ইসরাফানা ফি আমরিনা ওয়া সাব্বিত আকদামানা ওয়ানসুরনা আলাল কাওমিল কাফিরিন", "হে আমাদের রব! আমাদের গুনাহ ও কাজে বাড়াবাড়ি ক্ষমা করুন, আমাদের পদক্ষেপ দৃঢ় করুন এবং কাফির সম্প্রদায়ের বিরুদ্ধে সাহায্য করুন।", "আলে ইমরান ১৪৭", 1, false, "", 120),
  d(13, 5, "আরোগ্যের দুআ", "اللَّهُمَّ رَبَّ النَّاسِ أَذْهِبِ الْبَاسَ اشْفِ أَنْتَ الشَّافِي لَا شَافِيَ إِلَّا أَنْتَ", "আল্লাহুম্মা রাব্বান নাসি আযহিবিল বা'সা, ইশফি আনতাশ শাফি, লা শাফিয়া ইল্লা আনতা", "হে আল্লাহ, মানুষের রব! কষ্ট দূর করুন, আরোগ্য দিন; আপনিই আরোগ্যদাতা, আপনি ছাড়া কোনো আরোগ্যদাতা নেই।", "বুখারি ৫৬৭৫", 1, false, "", 130),
  d(14, 4, "সফরের দুআ", "اللَّهُمَّ إِنَّا نَسْأَلُكَ فِي سَفَرِنَا هَذَا الْبِرَّ وَالتَّقْوَى وَمِنَ الْعَمَلِ مَا تَرْضَى", "আল্লাহুম্মা ইন্না নাসআলুকা ফি সাফারিনা হাযাল বিররা ওয়াত তাকওয়া ওয়া মিনাল আমালি মা তারদা", "হে আল্লাহ! এই সফরে আমরা আপনার কাছে নেকি, তাকওয়া ও আপনার সন্তুষ্টিজনক আমল প্রার্থনা করি।", "মুসলিম ১৩৪২", 1, false, "", 140),
];

export const worshipItems = [
  { id: 1, key: "fajr_farz", titleBn: "ফজর", kind: "farz", category: "prayer", sortOrder: 10 },
  { id: 2, key: "dhuhr_farz", titleBn: "যোহর", kind: "farz", category: "prayer", sortOrder: 20 },
  { id: 3, key: "asr_farz", titleBn: "আসর", kind: "farz", category: "prayer", sortOrder: 30 },
  { id: 4, key: "maghrib_farz", titleBn: "মাগরিব", kind: "farz", category: "prayer", sortOrder: 40 },
  { id: 5, key: "isha_farz", titleBn: "এশা", kind: "farz", category: "prayer", sortOrder: 50 },
  { id: 6, key: "fajr_sunnah", titleBn: "ফজরের সুন্নত (২ রাকাত)", kind: "sunnah", category: "prayer", sortOrder: 60 },
  { id: 7, key: "dhuhr_sunnah_before", titleBn: "যোহরের আগের সুন্নত (৪ রাকাত)", kind: "sunnah", category: "prayer", sortOrder: 70 },
  { id: 8, key: "dhuhr_sunnah_after", titleBn: "যোহরের পরের সুন্নত (২ রাকাত)", kind: "sunnah", category: "prayer", sortOrder: 80 },
  { id: 9, key: "maghrib_sunnah", titleBn: "মাগরিবের সুন্নত (২ রাকাত)", kind: "sunnah", category: "prayer", sortOrder: 90 },
  { id: 10, key: "isha_sunnah", titleBn: "এশার সুন্নত (২ রাকাত)", kind: "sunnah", category: "prayer", sortOrder: 100 },
  { id: 11, key: "witr", titleBn: "বিতর (৩ রাকাত)", kind: "witr", category: "prayer", sortOrder: 110 },
  { id: 12, key: "tilawat", titleBn: "কুরআন তিলাওয়াত", kind: "tilawat", category: "quran", sortOrder: 120 },
  { id: 13, key: "zikr", titleBn: "সকাল-সন্ধ্যার যিকির", kind: "zikr", category: "dhikr", sortOrder: 130 },
  { id: 14, key: "nafl_fast", titleBn: "নফল রোজা", kind: "fasting", category: "fast", sortOrder: 140 },
];

export const tasbihPresets = [
  { id: 1, nameBn: "সুবহানাল্লাহ", target: 33, isCustom: false, sortOrder: 1 },
  { id: 2, nameBn: "আলহামদুলিল্লাহ", target: 33, isCustom: false, sortOrder: 2 },
  { id: 3, nameBn: "আল্লাহু আকবার", target: 34, isCustom: false, sortOrder: 3 },
  { id: 4, nameBn: "লা ইলাহা ইল্লাল্লাহ", target: 100, isCustom: false, sortOrder: 4 },
  { id: 5, nameBn: "আস্তাগফিরুল্লাহ", target: 100, isCustom: false, sortOrder: 5 },
  { id: 6, nameBn: "দরুদ শরিফ", target: 100, isCustom: false, sortOrder: 6 },
];

export const cities = [
  { id: "bd-dhaka", nameBn: "ঢাকা", nameEn: "Dhaka", countryBn: "বাংলাদেশ", lat: 23.8103, lon: 90.4125, timezone: "Asia/Dhaka" },
  { id: "bd-chattogram", nameBn: "চট্টগ্রাম", nameEn: "Chattogram", countryBn: "বাংলাদেশ", lat: 22.3569, lon: 91.7832, timezone: "Asia/Dhaka" },
  { id: "bd-sylhet", nameBn: "সিলেট", nameEn: "Sylhet", countryBn: "বাংলাদেশ", lat: 24.8949, lon: 91.8687, timezone: "Asia/Dhaka" },
  { id: "bd-rajshahi", nameBn: "রাজশাহী", nameEn: "Rajshahi", countryBn: "বাংলাদেশ", lat: 24.3745, lon: 88.6042, timezone: "Asia/Dhaka" },
  { id: "bd-khulna", nameBn: "খুলনা", nameEn: "Khulna", countryBn: "বাংলাদেশ", lat: 22.8456, lon: 89.5403, timezone: "Asia/Dhaka" },
  { id: "bd-barishal", nameBn: "বরিশাল", nameEn: "Barishal", countryBn: "বাংলাদেশ", lat: 22.701, lon: 90.3535, timezone: "Asia/Dhaka" },
  { id: "bd-rangpur", nameBn: "রংপুর", nameEn: "Rangpur", countryBn: "বাংলাদেশ", lat: 25.7439, lon: 89.2752, timezone: "Asia/Dhaka" },
  { id: "bd-mymensingh", nameBn: "ময়মনসিংহ", nameEn: "Mymensingh", countryBn: "বাংলাদেশ", lat: 24.7471, lon: 90.4203, timezone: "Asia/Dhaka" },
  { id: "bd-cumilla", nameBn: "কুমিল্লা", nameEn: "Cumilla", countryBn: "বাংলাদেশ", lat: 23.4607, lon: 91.1809, timezone: "Asia/Dhaka" },
  { id: "bd-coxsbazar", nameBn: "কক্সবাজার", nameEn: "Cox's Bazar", countryBn: "বাংলাদেশ", lat: 21.4272, lon: 92.0058, timezone: "Asia/Dhaka" },
  { id: "world-makkah", nameBn: "মক্কা", nameEn: "Makkah", countryBn: "সৌদি আরব", lat: 21.4225, lon: 39.8262, timezone: "Asia/Riyadh" },
  { id: "world-madinah", nameBn: "মদিনা", nameEn: "Madinah", countryBn: "সৌদি আরব", lat: 24.4672, lon: 39.6111, timezone: "Asia/Riyadh" },
];

export const methods = [
  { id: "ifb", nameBn: "ইসলামিক ফাউন্ডেশন বাংলাদেশ", fajrAngle: 18, ishaAngle: 18, ishaMinutes: 0, madhab: "hanafi" },
  { id: "mwl", nameBn: "মুসলিম ওয়ার্ল্ড লিগ", fajrAngle: 18, ishaAngle: 17, ishaMinutes: 0, madhab: "shafi" },
  { id: "umm_al_qura", nameBn: "উম্মুল কুরা (মক্কা)", fajrAngle: 18.5, ishaAngle: 0, ishaMinutes: 90, madhab: "shafi" },
  { id: "karachi", nameBn: "করাচি বিশ্ববিদ্যালয়", fajrAngle: 18, ishaAngle: 18, ishaMinutes: 0, madhab: "hanafi" },
  { id: "isna", nameBn: "উত্তর আমেরিকা (ISNA)", fajrAngle: 15, ishaAngle: 15, ishaMinutes: 0, madhab: "shafi" },
  { id: "egypt", nameBn: "মিসরীয় জরিপ সংস্থা", fajrAngle: 19.5, ishaAngle: 17.5, ishaMinutes: 0, madhab: "shafi" },
];

export const prayerBase: Record<string, string> = {
  imsak: "04:57", fajr: "05:07", sunrise: "06:31", dhuhr: "11:58", asr: "15:18",
  sunset: "17:16", maghrib: "17:16", isha: "18:30", midnight: "23:59", firstThird: "20:30", lastThird: "01:30",
};

export const observances = [
  { id: 1, key: "hijri_new_year", titleBn: "হিজরি নববর্ষ", descriptionBn: "নতুন হিজরি বর্ষের সূচনা।", hijriMonth: 1, hijriDay: 1, kind: "observance" },
  { id: 2, key: "ashura", titleBn: "আশুরা", descriptionBn: "মুহাররমের ১০ তারিখ। এই দিনের রোজা রাখা মুস্তাহাব।", hijriMonth: 1, hijriDay: 10, kind: "recommended" },
  { id: 3, key: "rabi_ul_awwal_12", titleBn: "পবিত্র میلাদুন্নবী", descriptionBn: "রবিউল আউয়ালের ১২ তারিখ; রাসূল (সা.)-এর জন্ম ও ওফাতের স্মরণ।", hijriMonth: 3, hijriDay: 12, kind: "recommended" },
  { id: 4, key: "shab_e_meraj", titleBn: "শবে মিরাজ", descriptionBn: "রজবের ২৭ তারিখের রাত; মিরাজের ঘটনা সংঘটিত হয়।", hijriMonth: 7, hijriDay: 27, kind: "recommended" },
  { id: 5, key: "shab_e_barat", titleBn: "শবে বরাত", descriptionBn: "শাবানের ১৫ তারিখের রাত; লাইলাতুন নিসফি মিন শাবান।", hijriMonth: 8, hijriDay: 15, kind: "recommended" },
  { id: 6, key: "ramadan_start", titleBn: "রমজান মাস শুরু", descriptionBn: "রমজান মাসের প্রথম দিন; সিয়াম শুরু।", hijriMonth: 9, hijriDay: 1, kind: "month" },
  { id: 7, key: "laylatul_qadr", titleBn: "লাইলাতুল কদর (সম্ভাব্য)", descriptionBn: "রমজানের ২৭তম রাত; বেজোড় রাতগুলোতে অনুসন্ধান করা হয়।", hijriMonth: 9, hijriDay: 27, kind: "recommended" },
  { id: 8, key: "eid_ul_fitr", titleBn: "ঈদুল ফিতর", descriptionBn: "শাওয়ালের ১ তারিখ; রমজানের শেষে ঈদ।", hijriMonth: 10, hijriDay: 1, kind: "eid" },
  { id: 9, key: "arafah", titleBn: "আরাফাহর দিন", descriptionBn: "জিলহজ্জের ৯ তারিখ; হজের গুরুত্বপূর্ণ দিন।", hijriMonth: 12, hijriDay: 9, kind: "recommended" },
  { id: 10, key: "eid_ul_adha", titleBn: "ঈদুল আযহা", descriptionBn: "জিলহজ্জের ১০ তারিখ; কুরবানির ঈদ।", hijriMonth: 12, hijriDay: 10, kind: "eid" },
];

export const packCatalog = [
  { id: "quran-text", version: "1.0.0", kind: "quran", language: "ar", title: "কুরআনের আরবি পাঠ", description: "মূল আরবি টেক্সট (হাফস) — ১১৪ সূরাহ, ৬২৩৬ আয়াত।", source: "Tanzil.net", license: "Creative Commons BY 3.0", checksum: "sha256:quran-text", sizeBytes: 1_240_000, rowCount: 6236, bundled: true, packId: "quran-text" },
  { id: "quran-translation-bn-default", version: "1.0.0", kind: "quran", language: "bn", title: "বাংলা কুরআন অনুবাদ (ডিফল্ট)", description: "আয়াতভিত্তিক বাংলা অনুবাদ ও অর্থ।", source: "বাংলা অনুবাদ প্যাক", license: "মুক্ত লাইসেন্স", checksum: "sha256:quran-bn-default", sizeBytes: 2_480_000, rowCount: 6236, bundled: true, packId: "quran-translation-bn-default" },
  { id: "hadith-bukhari", version: "1.0.0", kind: "hadith", language: "bn", title: "সহিহ বুখারি", description: "আরবি ও বাংলা অনুবাদসহ ৭৫৬৩টি হাদিস।", source: "Sunnah.com", license: "মুক্ত লাইসেন্স", checksum: "sha256:hadith-bukhari", sizeBytes: 18_600_000, rowCount: 7563, bundled: true, packId: "hadith-bukhari" },
  { id: "duas-core", version: "1.0.0", kind: "duas", language: "bn", title: "দুআ ও আযকার (মূল)", description: "দৈনন্দিন দুআ, সকাল-সন্ধ্যার আযকার ও অর্থ।", source: "Hisnul Muslim", license: "মুক্ত লাইসেন্স", checksum: "sha256:duas-core", sizeBytes: 880_000, rowCount: 240, bundled: true, packId: "duas-core" },
  { id: "quran-translation-bn-zohorul", version: "1.0.0", kind: "quran", language: "bn", title: "তাফসিরে যোহরুল কুরআন", description: "বিস্তারিত বাংলা তাফসিরভিত্তিক অনুবাদ (ঐচ্ছিক)।", source: "যোহরুল কুরআন", license: "মুক্ত লাইসেন্স", checksum: "sha256:quran-bn-zohorul", sizeBytes: 5_700_000, rowCount: 6236, bundled: false, packId: "quran-translation-bn-zohorul" },
  { id: "hadith-muslim", version: "1.0.0", kind: "hadith", language: "bn", title: "সহিহ মুসলিম", description: "আরবি ও বাংলা অনুবাদসহ সহিহ মুসলিম (ঐচ্ছিক)।", source: "Sunnah.com", license: "মুক্ত লাইসেন্স", checksum: "sha256:hadith-muslim", sizeBytes: 17_900_000, rowCount: 7459, bundled: false, packId: "hadith-muslim" },
  { id: "hadith-nawawi", version: "1.0.0", kind: "hadith", language: "bn", title: "ইমাম নববীর চল্লিশ হাদিস", description: "চল্লিশটি গুরুত্বপূর্ণ হাদিস ও ব্যাখ্যা (ঐচ্ছিক)।", source: "Nawawi", license: "মুক্ত লাইসেন্স", checksum: "sha256:hadith-nawawi", sizeBytes: 420_000, rowCount: 42, bundled: false, packId: "hadith-nawawi" },
];
