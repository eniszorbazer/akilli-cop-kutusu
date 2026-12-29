import { useState } from 'react';
import { View } from 'react-native';
import Svg, { ClipPath, Defs, G, Line, Path, Polyline, Rect, Text as SvgText } from 'react-native-svg';
import { R, seviyeRengi } from './tema';

// Kutu: gövde içindeki dolgu doluluğu, kesikli çizgi kilit eşiğini, kapak açık/kapalı durumunu gösterir
export function KutuCizimi({ yuzde, esik, kapak, boyut = 200 }) {
  const ust = 62;
  const alt = 226;
  const y = (p) => alt - ((alt - ust) * Math.min(100, Math.max(0, p))) / 100;
  const dolgu = yuzde == null ? R.bos : seviyeRengi(yuzde, esik);
  return (
    <Svg width={boyut * 0.82} height={boyut} viewBox="0 -34 200 278">
      <Defs>
        <ClipPath id="ic">
          <Path d={`M32 ${ust} L168 ${ust} L156 ${alt} L44 ${alt} Z`} />
        </ClipPath>
      </Defs>
      <Path d="M24 54 L176 54 L163 236 L37 236 Z" fill={R.govde} />
      <Path d={`M32 ${ust} L168 ${ust} L156 ${alt} L44 ${alt} Z`} fill={R.bos} />
      <G clipPath="url(#ic)">
        <Rect x="20" y={y(yuzde ?? 0)} width="160" height={alt - y(yuzde ?? 0)} fill={dolgu} />
        <Line x1="20" x2="180" y1={y(esik)} y2={y(esik)} stroke={R.govde} strokeWidth="2" strokeDasharray="7 5" />
      </G>
      <G transform={kapak ? 'rotate(24 180 50)' : undefined}>
        <Rect x="16" y="36" width="168" height="16" rx="6" fill={R.govde} />
        <Rect x="84" y="26" width="32" height="12" rx="5" fill={R.govde} />
      </G>
    </Svg>
  );
}

function useGenislik() {
  const [g, setG] = useState(0);
  return [g, (e) => setG(Math.round(e.nativeEvent.layout.width))];
}

// Doluluk geçmişi. saat: gösterilen aralık (24 ya da 168)
export function GecmisGrafigi({ noktalar, saat, esik }) {
  const [g, olc] = useGenislik();
  const h = 170;
  const sol = 34;
  const alt = h - 24;
  const simdi = Date.now();
  const bas = simdi - saat * 3600e3;
  const x = (t) => sol + ((g - sol - 8) * (t - bas)) / (simdi - bas);
  const y = (p) => 10 + ((alt - 10) * (100 - p)) / 100;
  const etiketler = [0, 1, 2, 3, 4].map((i) => {
    const t = bas + ((simdi - bas) * i) / 4;
    const d = new Date(t);
    const iki = (n) => String(n).padStart(2, '0');
    return {
      t,
      ad: saat <= 24 ? `${iki(d.getHours())}:${iki(d.getMinutes())}` : `${iki(d.getDate())}.${iki(d.getMonth() + 1)}`,
    };
  });
  const pts = noktalar.map((n) => [x(Math.max(bas, Date.parse(n.zaman))), y(n.yuzde)]);
  const cizgi = pts.map((p) => p.map((v) => v.toFixed(1)).join(',')).join(' ');
  return (
    <View onLayout={olc} style={{ height: h }}>
      {g > 0 && (
        <Svg width={g} height={h}>
          {[0, 50, 100].map((p) => (
            <G key={p}>
              <Line x1={sol} x2={g - 8} y1={y(p)} y2={y(p)} stroke={R.cizgi} strokeWidth="1" />
              <SvgText x={sol - 6} y={y(p) + 4} fontSize="11" fill={R.soluk} textAnchor="end">
                {p}
              </SvgText>
            </G>
          ))}
          <Line x1={sol} x2={g - 8} y1={y(esik)} y2={y(esik)} stroke={R.kirmizi} strokeWidth="1.5" strokeDasharray="5 4" />
          {pts.length > 1 && (
            <>
              <Path
                d={`M${pts[0][0]} ${alt} L${pts.map((p) => p.join(' ')).join(' L')} L${pts[pts.length - 1][0]} ${alt} Z`}
                fill={R.yesil}
                opacity={0.14}
              />
              <Polyline points={cizgi} fill="none" stroke={R.yesil} strokeWidth="2.5" strokeLinejoin="round" />
            </>
          )}
          {etiketler.map((e, i) => (
            <SvgText
              key={i}
              x={x(e.t)}
              y={h - 6}
              fontSize="11"
              fill={R.soluk}
              textAnchor={i === 0 ? 'start' : i === 4 ? 'end' : 'middle'}
            >
              {e.ad}
            </SvgText>
          ))}
        </Svg>
      )}
    </View>
  );
}

const GUNLER = ['Paz', 'Pzt', 'Sal', 'Çar', 'Per', 'Cum', 'Cmt'];

export function GunlukCubuklar({ gunler }) {
  const [g, olc] = useGenislik();
  const h = 130;
  const enCok = Math.max(1, ...gunler.map((d) => d.acilma));
  const adim = g / Math.max(1, gunler.length);
  return (
    <View onLayout={olc} style={{ height: h }}>
      {g > 0 && (
        <Svg width={g} height={h}>
          {gunler.map((d, i) => {
            const boy = (d.acilma / enCok) * (h - 48);
            const orta = adim * (i + 0.5);
            const bugun = i === gunler.length - 1;
            const [yil, ay, gun] = d.gun.split('-').map(Number);
            return (
              <G key={d.gun}>
                <Rect x={orta - 13} y={h - 24 - boy} width="26" height={Math.max(boy, 2)} rx="4" fill={bugun ? R.yesil : '#A9C9B8'} />
                <SvgText x={orta} y={h - 30 - boy} fontSize="12" fill={R.yazi} textAnchor="middle">
                  {d.acilma}
                </SvgText>
                <SvgText x={orta} y={h - 6} fontSize="11" fill={R.soluk} textAnchor="middle">
                  {bugun ? 'Bugün' : GUNLER[new Date(yil, ay - 1, gun).getDay()]}
                </SvgText>
              </G>
            );
          })}
        </Svg>
      )}
    </View>
  );
}
