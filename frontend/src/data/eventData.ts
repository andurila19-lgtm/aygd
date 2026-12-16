export interface ScheduleItem {
  time: string;
  title: string;
  location: string;
  description: string;
}

export interface ScheduleDay {
  id: string;
  label: string;
  date: string;
  theme: string;
  items: ScheduleItem[];
}

export interface Commission {
  code: string;
  title: string;
  focus: string;
  sdgs: string[];
}

export interface SponsorshipTier {
  name: string;
  badge: string;
  benefits: string[];
  highlighted?: boolean;
}

export interface FaqItem {
  question: string;
  answer: string;
}

export const EVENT_META = {
  name: 'ASEAN Youth Geotourism & Diplomacy Summit 2027',
  shortName: 'AYGD Summit 2027',
  organizer: 'Pengurus Pusat KAMMI',
  dates: '3–6 Juni 2027',
  location: 'Mataram & Rinjani Geopark, Lombok, Indonesia',
  countdownTargetIso: '2027-06-03T08:00:00+08:00',
  sdgs: [4, 8, 11, 13, 14, 15, 16, 17],
};

export const KEY_STATS = [
  { value: '200', label: 'Youth Delegates' },
  { value: '11', label: 'ASEAN Nations' },
  { value: '5', label: 'Thematic Commissions' },
  { value: '4', label: 'Summit Days' },
];

export const SCHEDULE_DAYS: ScheduleDay[] = [
  {
    id: 'day-0',
    label: 'Hari 0',
    date: 'Kamis, 3 Juni 2027',
    theme: 'Arrival, Cultural Welcome & Diplomatic Briefing',
    items: [
      {
        time: '08:00 – 14:00 WITA',
        title: 'Registrasi Delegasi & Check-in',
        location: 'Prime Park Hotel Mataram',
        description: 'Verifikasi berkas delegasi internasional, pembagian summit kit, dan orientasi teknis.',
      },
      {
        time: '15:30 – 17:30 WITA',
        title: 'ASEAN Youth Ice-Breaking & Commission Briefing',
        location: 'Prime Park Hotel Mataram',
        description: 'Pertemuan awal antar-delegasi 11 negara ASEAN dan pengarahan tata tertib sidang komisi.',
      },
      {
        time: '19:00 – 21:30 WITA',
        title: 'Gala Welcome Dinner & Sasak Cultural Showcase',
        location: 'Ballroom Prime Park Hotel Mataram',
        description: 'Jamuan makan malam resmi bersama tokoh daerah NTB dan pertunjukan seni tradisional Sasak.',
      },
    ],
  },
  {
    id: 'day-1',
    label: 'Hari 1',
    date: 'Jumat, 4 Juni 2027',
    theme: 'Opening Ceremony, Ministerial Dialogue & Commission Sessions',
    items: [
      {
        time: '08:30 – 10:30 WITA',
        title: 'Opening Ceremony & Keynote Address',
        location: 'Auditorium Universitas Mataram',
        description: 'Pembukaan resmi AYGD Summit 2027 oleh PP KAMMI, Pemerintah Provinsi NTB, dan perwakilan Sekretariat ASEAN.',
      },
      {
        time: '11:00 – 12:30 WITA',
        title: 'High-Level Panel: Geotourism & Regional Youth Diplomacy',
        location: 'Auditorium Universitas Mataram',
        description: 'Diskusi panel lintas sektor mengenai konservasi geopark, ekonomi hijau, dan peran diplomasi pemuda.',
      },
      {
        time: '14:00 – 17:30 WITA',
        title: 'Parallel Commission Sessions (I & II)',
        location: 'Fakultas & Ruang Sidang Universitas Mataram',
        description: 'Perumusan draf kebijakan dan rancangan proyek lintas negara pada 5 komisi tematik.',
      },
    ],
  },
  {
    id: 'day-2',
    label: 'Hari 2',
    date: 'Sabtu, 5 Juni 2027',
    theme: 'Rinjani Geopark Field Action & Coastal Mangrove Restoration',
    items: [
      {
        time: '07:00 – 12:00 WITA',
        title: 'Aksi Lapangan Konservasi Mangrove & Ekosistem Pesisir',
        location: 'Kawasan Pesisir Lombok',
        description: 'Penanaman bibit mangrove bersama komunitas lokal, edukasi ekowisata pesisir, dan dokumentasi karbon biru.',
      },
      {
        time: '13:30 – 16:30 WITA',
        title: 'Geotourism Community Immersion',
        location: 'Desa Wisata Penyangga Geopark Rinjani',
        description: 'Dialog langsung dengan pelaku UMKM ekowisata, pengrajin tenun, dan pengelola geowisata berbasis masyarakat.',
      },
      {
        time: '19:30 – 21:30 WITA',
        title: 'Drafting Final Lombok Youth Charter',
        location: 'Prime Park Hotel Mataram',
        description: 'Finalisasi naskah deklarasi pemuda ASEAN dan penyelarasan 5 rancangan proyek kolaboratif.',
      },
    ],
  },
  {
    id: 'day-3',
    label: 'Hari 3',
    date: 'Minggu, 6 Juni 2027',
    theme: 'Plenary Adoption, Charter Signing & Closing',
    items: [
      {
        time: '09:00 – 11:30 WITA',
        title: 'Sidang Pleno & Presentasi 5 Rancangan Proyek Lintas Negara',
        location: 'Prime Park Hotel Mataram',
        description: 'Pemaparan hasil kerja 5 komisi di hadapan panel juri, mitra strategis, dan perwakilan pemerintah.',
      },
      {
        time: '11:30 – 12:30 WITA',
        title: 'Deklarasi & Penandatanganan Lombok Youth Charter',
        location: 'Prime Park Hotel Mataram',
        description: 'Pengesahan resmi Lombok Youth Charter dan peluncuran ASEAN Youth Collaboration Network.',
      },
      {
        time: '13:30 – 15:30 WITA',
        title: 'Closing Ceremony & Certificate Awarding',
        location: 'Prime Park Hotel Mataram',
        description: 'Penyerahan sertifikat delegasi, penghargaan proyek terbaik, dan penutupan resmi AYGD Summit 2027.',
      },
    ],
  },
];

export const COMMISSIONS: Commission[] = [
  {
    code: 'Komisi I',
    title: 'Sustainable Geopark & Eco-Tourism Governance',
    focus: 'Tata kelola destinasi geowisata berkelanjutan, kapasitas dukung lingkungan, dan kebijakan perlindungan kawasan geopark di ASEAN.',
    sdgs: ['SDG 11', 'SDG 15'],
  },
  {
    code: 'Komisi II',
    title: 'Blue Carbon, Mangrove & Coastal Resilience',
    focus: 'Restorasi ekosistem mangrove, mitigasi krisis iklim pesisir, dan pemberdayaan ekonomi biru bagi masyarakat lokal.',
    sdgs: ['SDG 13', 'SDG 14'],
  },
  {
    code: 'Komisi III',
    title: 'Creative Economy & Local Heritage Preservation',
    focus: 'Penguatan UMKM berbasis budaya lokal, pelestarian wastra tenun dan kearifan adat dalam rantai nilai pariwisata.',
    sdgs: ['SDG 8', 'SDG 11'],
  },
  {
    code: 'Komisi IV',
    title: 'Youth Diplomacy & Cross-Border Collaboration',
    focus: 'Mekanisme diplomasi publik pemuda ASEAN, pertukaran pengetahuan lintas negara, dan penguatan jejaring kepemimpinan regional.',
    sdgs: ['SDG 16', 'SDG 17'],
  },
  {
    code: 'Komisi V',
    title: 'Digital Storytelling & Responsible Travel Literacy',
    focus: 'Kampanye digital pariwisata bertanggung jawab, literasi ekologi bagi pelancong muda, dan promosi geopark ASEAN.',
    sdgs: ['SDG 4', 'SDG 17'],
  },
];

export const CHARTER_OUTCOMES = [
  {
    title: 'Lombok Youth Charter',
    description: 'Dokumen komitmen bersama pemuda 11 negara ASEAN mengenai standar geowisata berkelanjutan dan diplomasi lingkungan.',
  },
  {
    title: 'AYGD Forum',
    description: 'Ruang dialog tahunan yang mempertemukan delegasi pemuda, akademisi, pemerintah daerah, dan mitra pembangunan.',
  },
  {
    title: 'ASEAN Youth Collaboration Network',
    description: 'Jejaring kerja lintas negara untuk mengeksekusi lima rancangan proyek kolaboratif pasca-konferensi.',
  },
];

export const SELECTION_STEPS = [
  { step: '01', title: 'Registrasi & Berkas', desc: 'Mengisi formulir daring serta melampirkan tautan CV dan esai singkat.' },
  { step: '02', title: 'Kurasi Administrasi', desc: 'Penilaian kesesuaian latar belakang, motivasi, dan pilihan komisi tematik.' },
  { step: '03', title: 'Wawancara Daring', desc: 'Sesi wawancara singkat berbahasa Inggris untuk kandidat jalur pendanaan.' },
  { step: '04', title: 'Letter of Acceptance', desc: 'Pengumuman resmi delegasi terpilih (Fully Funded & Partially Funded).' },
];

export const SPONSORSHIP_TIERS: SponsorshipTier[] = [
  {
    name: 'Platinum Partner',
    badge: 'Utama',
    highlighted: true,
    benefits: [
      'Penempatan logo utama pada panggung, backdrop, dan seluruh materi publikasi resmi',
      'Slot keynote atau panelis pada sesi High-Level Dialogue di Universitas Mataram',
      'Booth pameran eksklusif selama 4 hari rangkaian acara',
      'Akses kurasi talenta muda ASEAN dan laporan dampak pasca-acara',
    ],
  },
  {
    name: 'Gold Partner',
    badge: 'Strategis',
    benefits: [
      'Penempatan logo pada materi cetak, digital, dan website resmi',
      'Kesempatan menjadi mitra pendukung salah satu Komisi Tematik',
      'Akses jaringan media dan dokumentasi resmi kegiatan',
    ],
  },
  {
    name: 'Community & Media Partner',
    badge: 'Kolaborasi',
    benefits: [
      'Publikasi silang konten pra-acara dan liputan langsung selama Summit',
      'Penempatan logo pada bagian mitra di website dan buku panduan delegasi',
      'Sertifikat apresiasi resmi dari PP KAMMI',
    ],
  },
];

export const FAQ_ITEMS: FaqItem[] = [
  {
    question: 'Siapa saja yang dapat mendaftar sebagai delegasi AYGD Summit 2027?',
    answer: 'Pemuda berusia 18–30 tahun dari 11 negara anggota ASEAN (termasuk Timor-Leste) yang memiliki ketertarikan pada isu geowisata, konservasi lingkungan, ekonomi kreatif, atau diplomasi pemuda.',
  },
  {
    question: 'Apa perbedaan kategori Fully Funded dan Partially Funded?',
    answer: 'Delegasi Fully Funded memperoleh dukungan penuh akomodasi, konsumsi, transportasi lokal selama acara, dan biaya program. Kategori Partially Funded menanggung sebagian biaya perjalanan menuju Lombok secara mandiri sementara fasilitas program utama disediakan panitia.',
  },
  {
    question: 'Bahasa apa yang digunakan selama konferensi berlangsung?',
    answer: 'Bahasa pengantar resmi selama sidang komisi, pleno, dan lokakarya adalah Bahasa Inggris, dengan dukungan fasilitator dwibahasa pada sesi interaksi komunitas lokal.',
  },
  {
    question: 'Bagaimana mekanisme pengajuan kemitraan atau sponsorship?',
    answer: 'Instansi pemerintah, perusahaan, maupun organisasi masyarakat sipil dapat mengisi formulir Mitra & Sponsor di halaman ini. Tim Partnership kami akan mengirimkan proposal resmi dan menjadwalkan audiensi.',
  },
];
