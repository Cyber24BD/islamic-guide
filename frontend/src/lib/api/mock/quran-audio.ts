// Mock handlers: Quran listening (reciters, surah audio, offline downloads).
// URLs point to the real public CDNs so preview playback works with internet.
import { surahs } from "./data-quran";
import { emit, emitChanged, nowISO, sleep } from "./state";

type Handler = (args: any[]) => unknown | Promise<unknown>;

const ISLAMIC = (edition: string) => (s: number) => `https://cdn.islamic.network/quran/audio-surah/128/${edition}/${s}.mp3`;
const MP3Q = (folder: string) => (s: number) => `https://cdn.mp3quran.net/audio/${folder}/r1/${String(s).padStart(3, "0")}.mp3`;

interface MockReciter {
  id: string;
  nameBn: string;
  nameEn: string;
  nameAr: string;
  style: "murattal" | "mujawwad";
  noteBn: string;
  source: string;
  bitrateKbps: number;
  url: (surah: number) => string;
}

const CATALOG: MockReciter[] = [
  { id: "alafasy", nameBn: "মিশারি রাশিদ আল-আফাসি", nameEn: "Mishary Rashid Alafasy", nameAr: "مشاري راشد العفاسي", style: "murattal", noteBn: "কুয়েতের প্রখ্যাত কারি; স্পষ্ট ও মধুর তিলাওয়াত", source: "Al Quran Cloud", bitrateKbps: 128, url: ISLAMIC("ar.misharyrashidalafasy") },
  { id: "sudais", nameBn: "আব্দুর রহমান আস-সুদাইস", nameEn: "Abdulrahman As-Sudais", nameAr: "عبد الرحمن السديس", style: "murattal", noteBn: "মক্কার মসজিদুল হারামের ইমাম; প্রাণবন্ত তিলাওয়াত", source: "mp3quran.net", bitrateKbps: 128, url: MP3Q("abdulrahman-sudais") },
  { id: "abdulbasit-murattal", nameBn: "আব্দুল বাসিত আব্দুস সামাদ (মুরাত্তাল)", nameEn: "Abdul Basit Abdus Samad (Murattal)", nameAr: "عبد الباسط عبد الصمد", style: "murattal", noteBn: "মিসরের কিংবদন্তি কারি; ধীর ও স্পষ্ট তিলাওয়াত", source: "Al Quran Cloud", bitrateKbps: 128, url: ISLAMIC("ar.abdulbasitmurattal") },
  { id: "abdulbasit-mujawwad", nameBn: "আব্দুল বাসিত (মুজাওয়াদ)", nameEn: "Abdul Basit (Mujawwad)", nameAr: "عبد الباسط عبد الصمد (مجود)", style: "mujawwad", noteBn: "কিংবদন্তি সুরেলা মুজাওয়াদ তিলাওয়াত", source: "Al Quran Cloud", bitrateKbps: 128, url: ISLAMIC("ar.abdulbasitmujawwad") },
  { id: "maher-muaiqly", nameBn: "মাহের আল-মুআইকিলি", nameEn: "Maher Al Muaiqly", nameAr: "ماهر المعيقلي", style: "murattal", noteBn: "মক্কার মসজিদুল হারামের ইমাম; স্পষ্ট ও মধুর তিলাওয়াত", source: "mp3quran.net", bitrateKbps: 128, url: MP3Q("maher-muaiqly") },
  { id: "minshawi-mujawwad", nameBn: "মুহাম্মাদ সিদ্দিক আল-মিনশাবি (মুজাওয়াদ)", nameEn: "Muhammad Siddiq Al-Minshawi (Mujawwad)", nameAr: "محمد صديق المنشاوي (مجود)", style: "mujawwad", noteBn: "মিসরের হৃদয়স্পর্শী মুজাওয়াদ তিলাওয়াত", source: "Al Quran Cloud", bitrateKbps: 128, url: ISLAMIC("ar.muhammadsiddiqalminshawimujawwad") },
  { id: "husary", nameBn: "মাহমুদ খলিল আল-হুসারি", nameEn: "Mahmoud Khalil Al-Husary", nameAr: "محمود خليل الحصري", style: "murattal", noteBn: "মিসরের প্রখ্যাত কারি; শেখার জন্য স্পষ্ট তিলাওয়াত", source: "mp3quran.net", bitrateKbps: 128, url: MP3Q("mahmoud-husary") },
  { id: "shuraim", nameBn: "সৌদ আশ-শুরাইম", nameEn: "Saud Ash-Shuraim", nameAr: "سعود الشريم", style: "murattal", noteBn: "মক্কার মসজিদুল হারামের ইমাম; স্পষ্ট তিলাওয়াত", source: "Al Quran Cloud", bitrateKbps: 128, url: ISLAMIC("ar.saudalshuraim") },
  { id: "yasser-dosari", nameBn: "ইয়াসির আদ-দুসারি", nameEn: "Yasser Ad-Dossari", nameAr: "ياسر الدوسري", style: "murattal", noteBn: "মক্কার মসজিদুল হারামের ইমাম; সুরেলা তিলাওয়াত", source: "Al Quran Cloud", bitrateKbps: 128, url: ISLAMIC("ar.yasseraldossari") },
  { id: "muhammad-ayyub", nameBn: "মুহাম্মাদ আইয়ুব", nameEn: "Muhammad Ayyub", nameAr: "محمد أيوب", style: "murattal", noteBn: "মদিনার মসজিদে নববীর সাবেক ইমাম; কোমল তিলাওয়াত", source: "Al Quran Cloud", bitrateKbps: 128, url: ISLAMIC("ar.muhammadayyub") },
  { id: "fares-abbad", nameBn: "ফারিস আব্বাদ", nameEn: "Fares Abbad", nameAr: "فارس عباد", style: "murattal", noteBn: "প্রখ্যাত কারি; হৃদয়গ্রাহী তিলাওয়াত", source: "Al Quran Cloud", bitrateKbps: 128, url: ISLAMIC("ar.faresabbad") },
  { id: "ahmed-ajmi", nameBn: "আহমাদ আল-আজমি", nameEn: "Ahmed Al-Ajmi", nameAr: "أحمد بن علي العجمي", style: "murattal", noteBn: "সৌদি আরবের প্রখ্যাত কারি; স্পষ্ট তিলাওয়াত", source: "Al Quran Cloud", bitrateKbps: 128, url: ISLAMIC("ar.ahmedalajmi") },
  { id: "juhani", nameBn: "আবদুল্লাহ আওয়াদ আল-জুহানি", nameEn: "Abdullah Awad Al-Juhani", nameAr: "عبدالله عواد الجهني", style: "murattal", noteBn: "মক্কার মসজিদুল হারামের ইমাম; সুরেলা তিলাওয়াত", source: "Al Quran Cloud", bitrateKbps: 128, url: ISLAMIC("ar.abdullahawadaljuhani") },
  { id: "tablawi", nameBn: "মোহাম্মাদ আত-তাবলাওয়ি", nameEn: "Mohamed At-Tablawi", nameAr: "محمد الطبلاوي", style: "murattal", noteBn: "মিসরের প্রখ্যাত কারি; শক্তিশালী ও সুরেলা তিলাওয়াত", source: "Al Quran Cloud", bitrateKbps: 128, url: ISLAMIC("ar.mohamedtablawi") },
  { id: "mahmoud-banna", nameBn: "মাহমুদ আলি আল-বান্না", nameEn: "Mahmoud Ali Al-Banna", nameAr: "محمود علي البنا", style: "murattal", noteBn: "মিসরের প্রখ্যাত কারি; কোমল ও সুরেলা তিলাওয়াত", source: "Al Quran Cloud", bitrateKbps: 128, url: ISLAMIC("ar.mahmoudalialbanna") },
];

const URLS: Record<string, (surah: number) => string> = {};
for (const r of CATALOG) URLS[r.id] = r.url;

const reciters = CATALOG.map(({ url: _url, ...meta }) => meta);

interface MockDownload {
  reciterId: string;
  surahId: number;
  surahNameBn: string;
  sizeBytes: number;
  downloadedAt: string;
}

const downloads = new Map<string, MockDownload>();

function keyOf(reciterId: string, surahId: number): string {
  return `${reciterId}:${surahId}`;
}

function findReciter(id: string): MockReciter | undefined {
  return CATALOG.find((r) => r.id === String(id));
}

function surahMeta(id: number) {
  return surahs.find((s) => s.id === id);
}

function mockSize(reciterId: string, surahId: number): number {
  const idSeed = reciterId.length * 41_000;
  return 850_000 + surahId * 420_000 + idSeed;
}

function getSurahAudio(reciterId: string, surahId: number) {
  const r = findReciter(reciterId);
  if (!r || surahId < 1 || surahId > 114) throw new Error("quran: not found");
  const meta = surahMeta(surahId);
  const remoteUrl = r.url(surahId);
  const dl = downloads.get(keyOf(r.id, surahId));
  return {
    reciterId: r.id,
    surahId,
    surahNameBn: meta?.nameBn ?? "",
    surahNameAr: meta?.nameAr ?? "",
    url: remoteUrl, // preview always streams from the CDN
    remoteUrl,
    downloaded: Boolean(dl),
    sizeBytes: dl?.sizeBytes ?? 0,
  };
}

const quranAudioHandlers: Record<string, Handler> = {
  "QuranService.ListReciters": () => reciters,
  "QuranService.GetSurahAudio": ([reciterId, surah]) => getSurahAudio(String(reciterId ?? ""), Number(surah)),
  "QuranService.ListAudioDownloads": () =>
    [...downloads.values()].map((d) => ({ ...d })),
  "QuranService.DownloadAudio": async ([reciterId, surah]) => {
    const r = findReciter(String(reciterId ?? ""));
    const n = Number(surah);
    if (!r || !Number.isInteger(n) || n < 1 || n > 114) throw new Error("quran: not found");
    const key = keyOf(r.id, n);
    if (downloads.has(key)) return getSurahAudio(r.id, n);
    const total = mockSize(r.id, n);
    const steps = 8;
    for (let i = 1; i <= steps; i++) {
      await sleep(70);
      const done = i === steps;
      emit("quran:audio-progress", {
        reciterId: r.id,
        surahId: n,
        current: Math.round((total * i) / steps),
        total,
        percent: Math.round((i / steps) * 100),
        done,
      });
    }
    downloads.set(key, {
      reciterId: r.id,
      surahId: n,
      surahNameBn: surahMeta(n)?.nameBn ?? "",
      sizeBytes: total,
      downloadedAt: nowISO(),
    });
    emitChanged("quran", "audio_downloaded");
    return getSurahAudio(r.id, n);
  },
  "QuranService.DeleteAudioDownload": ([reciterId, surah]) => {
    const r = findReciter(String(reciterId ?? ""));
    if (!r) throw new Error("quran: not found");
    downloads.delete(keyOf(r.id, Number(surah)));
    emitChanged("quran", "audio_removed");
    return null;
  },
};

export { quranAudioHandlers };
