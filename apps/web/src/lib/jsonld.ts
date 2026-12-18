/** A JSON-LD <script> for {@html}. "<" is escaped so page data can never close the tag. */
export const jsonLdScript = (data: unknown) =>
	`<script type="application/ld+json">${JSON.stringify(data).replace(/</g, '\\u003c')}</script>`;
