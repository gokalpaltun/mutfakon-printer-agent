package main

// 100x100 mm at 203 dpi = 800x800 dots. Frame + Code128 + text, to check size, alignment and scanning.
const testLabelZPL = "^XA^CI28^PW800^LL800^LH0,0" +
	"^FO10,10^GB780,780,4^FS" +
	"^FO40,40^A0N,60,60^FDMutfak On^FS" +
	"^FO40,120^A0N,36,36^FDEtiket test 100x100 mm^FS" +
	"^FO40,220^BY3,3,160^BCN,160,N,N,N^FDL3010-KM^FS" +
	"^FO40,400^A0N,48,48^FDL3010-KM^FS" +
	"^FO40,500^A0N,36,36^FDSKT: 31.12.2026   Ç Ğ İ Ö Ş Ü^FS" +
	"^PQ1^XZ"
