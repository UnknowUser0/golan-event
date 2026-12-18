// Stock photos (Unsplash, see img/CREDITS.md) and the Blender-rendered logo burst.
import konser from './img/konser.jpg';
import konserSm from './img/konser-sm.jpg';
import festivalSm from './img/festival-sm.jpg';
import jazzSm from './img/jazz-sm.jpg';
import workshopSm from './img/workshop-sm.jpg';
import kulinerSm from './img/kuliner-sm.jpg';
export const heroPhoto = konser;
/** The three photos pinned on the home hero. */
export const collage = { festival: festivalSm, konser: konserSm, jazz: jazzSm };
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
