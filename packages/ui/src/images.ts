// Stock photos (Unsplash, see img/CREDITS.md) and the Blender-rendered logo burst.
import konser from './img/konser.jpg';
import konserSm from './img/konser-sm.webp';
import konserXs from './img/konser-xs.webp';
import festivalXs from './img/festival-xs.webp';
import jazzXs from './img/jazz-xs.webp';
import festivalSm from './img/festival-sm.webp';
import jazzSm from './img/jazz-sm.webp';
import workshopSm from './img/workshop-sm.webp';
import kulinerSm from './img/kuliner-sm.webp';
export const heroPhoto = konser;
/** The three photos pinned on the home hero: a 420w and a 720w file each, so phones fetch the small one. */
const pic = (xs: string, sm: string) => ({ src: sm, srcset: `${xs} 420w, ${sm} 720w` });
export const collage = { festival: pic(festivalXs, festivalSm), konser: pic(konserXs, konserSm), jazz: pic(jazzXs, jazzSm) };
const BY_CATEGORY: [RegExp, string][] = [
	[/musik|konser|band|pop|rock|dj/i, konserSm],
	[/jazz|akustik|orkestra/i, jazzSm],
	[/workshop|seminar|kelas|konferensi|talk/i, workshopSm],
	[/kuliner|makan|food|kopi|bazar/i, kulinerSm],
	[/festival/i, festivalSm]
];
const ANY = [konserSm, festivalSm, jazzSm, workshopSm, kulinerSm];
/** A stand-in cover for events without an uploaded image: by category, else stable per id. */
export function placeholderCover(category = '', id = ''): string {
	for (const [re, src] of BY_CATEGORY) if (re.test(category)) return src;
	let h = 0;
	for (const c of id) h = (h * 31 + c.charCodeAt(0)) >>> 0;
	return ANY[h % ANY.length];
}
