import QRCode from "qrcode";

export const scanUrl = (base: string, code: string): string => `${base}/q/${code}`;

/** Level Q survives a scuffed sticker. */
export const qrSvg = (text: string): Promise<string> =>
  QRCode.toString(text, { type: "svg", errorCorrectionLevel: "Q", margin: 4 });
