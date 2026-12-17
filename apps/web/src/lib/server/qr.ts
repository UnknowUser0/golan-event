import QRCode from 'qrcode';

/**
 * Renders a QR as inline SVG on the server: no client JS, crisp at any size,
 * and the payload never leaves our origin. Error correction M survives a
 * cracked phone screen without making the code too dense to scan.
 */
export function qrSvg(text: string): Promise<string> {
	return QRCode.toString(text, { type: 'svg', margin: 2, errorCorrectionLevel: 'M', color: { dark: '#1E2433', light: '#FFFFFF' } });
}
