// Mermaid のマークダウン抽出・向き切替、SVG/PNG 書き出しユーティリティ。

// マークダウン文書から最初の ```mermaid コードブロックの中身を取り出す。
// フェンスが無ければ全体を Mermaid ソースとみなす。
export function extractMermaid(markdown) {
  const m = markdown.match(/```mermaid\s*\n([\s\S]*?)```/);
  return m ? m[1] : markdown;
}

// マークダウン中の図宣言行 `gitGraph LR:/TB:/BT:` の向きを置換する。
// 見つからなければ元のまま返す。
//
// 重要: 行頭アンカー（m フラグ）で「行頭の gitGraph」だけを対象にする。
// frontmatter 内にはインデントされた設定キー `  gitGraph:` が図宣言より前に出現するため、
// 方向を任意にした無アンカーの正規表現だと**こちら**を先に書き換えてしまい、
// frontmatter が壊れて mainBranchName が失われる。すると master など main 以外を
// 基準にしたグラフで `checkout master` が「未作成ブランチ」エラーになる。
export function setOrientation(markdown, dir) {
  return markdown.replace(/^gitGraph(?:[ \t]+(?:LR|TB|BT))?[ \t]*:/m, `gitGraph ${dir}:`);
}

// マークダウンから現在の向き（LR/TB/BT、既定 LR）を読み取る。行頭の図宣言行のみを見る。
export function getOrientation(markdown) {
  const m = markdown.match(/^gitGraph[ \t]+(LR|TB|BT)[ \t]*:/m);
  return m ? m[1] : 'LR';
}

// レンダリング済みの SVG 要素を整形済み文字列にして返す。
export function svgToString(svgEl) {
  const clone = svgEl.cloneNode(true);
  if (!clone.getAttribute('xmlns')) {
    clone.setAttribute('xmlns', 'http://www.w3.org/2000/svg');
  }
  return new XMLSerializer().serializeToString(clone);
}

// SVG 要素を PNG の Blob へ変換する（scale 倍で描画）。
export function svgToPngBlob(svgEl, scale = 2) {
  return new Promise((resolve, reject) => {
    const svgStr = svgToString(svgEl);
    // 描画サイズを決める（bbox 優先、無ければ viewBox / 属性）。
    let width = svgEl.viewBox?.baseVal?.width || svgEl.clientWidth || 800;
    let height = svgEl.viewBox?.baseVal?.height || svgEl.clientHeight || 600;
    try {
      const bb = svgEl.getBBox();
      if (bb.width && bb.height) {
        width = bb.width;
        height = bb.height;
      }
    } catch (_) {
      /* getBBox は未アタッチだと失敗するので無視 */
    }

    const blob = new Blob([svgStr], { type: 'image/svg+xml;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const img = new Image();
    img.onload = () => {
      const canvas = document.createElement('canvas');
      canvas.width = Math.max(1, Math.round(width * scale));
      canvas.height = Math.max(1, Math.round(height * scale));
      const ctx = canvas.getContext('2d');
      // 透過ではなくダーク背景で塗る（プレビューと見た目を合わせる）。
      ctx.fillStyle = '#1e1e1e';
      ctx.fillRect(0, 0, canvas.width, canvas.height);
      ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
      URL.revokeObjectURL(url);
      canvas.toBlob((b) => {
        if (b) resolve(b);
        else reject(new Error('PNG 変換に失敗しました'));
      }, 'image/png');
    };
    img.onerror = () => {
      URL.revokeObjectURL(url);
      reject(new Error('SVG の読み込みに失敗しました'));
    };
    img.src = url;
  });
}

// Blob を「data: を除いた」Base64 文字列にする（Go 側 SavePNG 用）。
export function blobToBase64(blob) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onloadend = () => {
      const s = String(reader.result);
      const comma = s.indexOf(',');
      resolve(comma >= 0 ? s.slice(comma + 1) : s);
    };
    reader.onerror = reject;
    reader.readAsDataURL(blob);
  });
}

// 画像 Blob をクリップボードへコピーする（対応していない環境では例外）。
export async function copyImageToClipboard(blob) {
  if (!navigator.clipboard || !window.ClipboardItem) {
    throw new Error('この環境では画像のクリップボードコピーに対応していません');
  }
  await navigator.clipboard.write([new ClipboardItem({ [blob.type]: blob })]);
}
