#!/usr/bin/env python3
"""Verify the exact formal stable Winc 0.4.408 appearance and canvas contract."""
import hashlib,pathlib,sys,urllib.request
PIN="b98006687a45dfcc3601cb049157e738c6c8cce5"
FILES={'crates/winc-app/src/app/plugins/code/appearance.rs': '446b79e911030c7100c4dea0965335969fad6f568081facaf890673b4d99c7a7', 'crates/winc-app/src/app/plugins/code/process.rs': '44a2839240843ea452adeee7314cd05072d60ef18a9a3955df6ed55b2dad40a9', 'crates/winc-app/src/app/plugins/code/messages/capabilities.rs': 'ac37adf0b831b2b11677de11189605a0c362f0e8778e77ed13018750ac921664', 'crates/winc-config/src/config.rs': '093af80986f7a4593c0f13cfbdf8d907bf790cbc172c57f8168eaecb096563cc', 'crates/winc-app/src/view/plugin_page/canvas.rs': 'b2fc35d2eaf5a4fb65a53daee2a2fe81e6d19c96c2e0c8f7761527fa04eadec5', 'crates/winc-app/src/plugin_page.rs': 'b48ccd807e38b4dabacbbd92eb1c02f18f4e001233fbc20d43bc9f62a33692c6'}
def read(name):
    if len(sys.argv)>1: raw=(pathlib.Path(sys.argv[1])/name).read_bytes()
    else:
        with urllib.request.urlopen(f"https://raw.githubusercontent.com/DEEIX-AI/Winc/{PIN}/{name}",timeout=60) as r: raw=r.read()
    assert hashlib.sha256(raw).hexdigest()==FILES[name],name
    return raw.decode()
appearance,process,caps,config,canvas,layout=[read(f) for f in FILES]
assert '("appearance", appearance.clone())' in process and 'messages::notification("winc/appearanceChanged", appearance.clone())' in appearance
assert 'format!("#{r:02x}{g:02x}{b:02x}{a:02x}")' in appearance
for name in ("background","popup","border","text","textMuted","textDim","accent","selection","error"):
    assert '"'+name+'"' in appearance
assert '"uiFont"' in appearance and 'Json::Number(self.fonts.ui.into())' in appearance
assert 'self.config.editor_font' in appearance and 'self.fonts.code' in appearance
assert 'UI_SIZE_RANGE: std::ops::RangeInclusive<f32> = 8.0..=24.0' in config
assert 'dark colors font.family font.weight font.size font.lineHeight uiFont.size page.lineHeight' in caps
assert 'let area = if full { paint.area } else { row };' in canvas
assert 'if wide || panel { 1200.0 }' in layout
print("Pinned Winc 0.4.408: live host appearance palette and UI size confirmed; font family/weight are editor font, full canvas and 1200px embedded column retained.")
