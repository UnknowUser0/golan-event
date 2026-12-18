// What an organization is about. The same list will be the interests a user picks
// at onboarding, so the slugs are what the backend stores: add here, never rename.
export const TOPICS = [
	{ value: 'budaya', label: 'Budaya' },
	{ value: 'anime', label: 'Anime dan manga' },
	{ value: 'musik', label: 'Musik' },
	{ value: 'kereta-api', label: 'Kereta dan lokomotif' },
	{ value: 'kuliner', label: 'Kuliner' },
	{ value: 'seni', label: 'Seni dan desain' },
	{ value: 'teknologi', label: 'Teknologi' },
	{ value: 'game', label: 'Game' },
	{ value: 'film', label: 'Film' },
	{ value: 'fotografi', label: 'Fotografi' },
	{ value: 'otomotif', label: 'Otomotif' },
	{ value: 'olahraga', label: 'Olahraga' },
	{ value: 'fashion', label: 'Fashion' },
	{ value: 'literasi', label: 'Buku dan literasi' },
	{ value: 'pendidikan', label: 'Pendidikan' },
	{ value: 'bisnis', label: 'Bisnis dan karier' },
	{ value: 'lingkungan', label: 'Lingkungan dan sosial' },
	{ value: 'kesehatan', label: 'Kesehatan' },
	{ value: 'keagamaan', label: 'Keagamaan' },
	{ value: 'lainnya', label: 'Lainnya' }
];

export const topicLabel = (v: string) => TOPICS.find((t) => t.value === v)?.label ?? v;
