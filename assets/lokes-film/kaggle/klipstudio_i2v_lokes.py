SIRKA, VYSKA = 832, 480     # 16:9 480p
DELKA = 81                  # snimku (81 = 5 s pri 16 fps)
KVANT = "Q4_K_S"            # Q3_K_M = mensi/rychlejsi
SEED = 7

# ===== 0) Stazeni vstupu z GitHubu (verejne) =====
import os, json, urllib.request
VSTUPY = "/kaggle/working/vstupy"; os.makedirs(VSTUPY, exist_ok=True)
BASE = "https://raw.githubusercontent.com/jayblack19/irimen/claude/project-thread-rrcdid/assets/lokes-film/kaggle/"
SOUBORY = ['Z03_odjezd.jpg', 'Z02_kopec.jpg', 'Z05_sousedka.jpg', 'Z04_zmrzlina.jpg', 'Z06_kolo.jpg', 'Z07_volant.jpg', 'Z08_cardas.jpg', 'G02_rodina.jpg', 'prompts.json']
for jm in SOUBORY:
    cil = os.path.join(VSTUPY, jm)
    if not os.path.exists(cil):
        urllib.request.urlretrieve(BASE + jm, cil)
    print("vstup", jm, os.path.getsize(cil))

import os, subprocess, sys
CU = "/tmp/ComfyUI"
def sh(c):
    print("$", c); r = subprocess.run(c, shell=True, text=True, capture_output=True)
    print(r.stdout[-3000:], r.stderr[-3000:]); r.check_returncode()
if not os.path.exists(CU):
    sh(f"git clone https://github.com/comfyanonymous/ComfyUI.git {CU}")
    sh(f"cd {CU} && git checkout 237920dcce5b5c100e91789f9058c486ceeb60cc")
    sh(f"git clone https://github.com/city96/ComfyUI-GGUF {CU}/custom_nodes/ComfyUI-GGUF")
    sh(f"cd {CU}/custom_nodes/ComfyUI-GGUF && git checkout 6ea2651e7df66d7585f6ffee804b20e92fb38b8a")
    sh(f"grep -v -E '^(torch|torchvision|torchaudio)([<>=].*)?$' {CU}/requirements.txt > /tmp/req.txt")
    sh(f"pip install -q -r /tmp/req.txt -r {CU}/custom_nodes/ComfyUI-GGUF/requirements.txt hf_transfer")
import torch; print("torch", torch.__version__, "GPU:", torch.cuda.get_device_name(0) if torch.cuda.is_available() else "ZADNE GPU!")
os.environ["HF_HUB_ENABLE_HF_TRANSFER"] = "1"
from huggingface_hub import hf_hub_download
import shutil
M = f"{CU}/models"
HI = f"Wan2.2-I2V-A14B-HighNoise-{KVANT}.gguf"; LO = f"Wan2.2-I2V-A14B-LowNoise-{KVANT}.gguf"
LHI = "wan2.2_i2v_lightx2v_4steps_lora_v1_high_noise.safetensors"; LLO = "wan2.2_i2v_lightx2v_4steps_lora_v1_low_noise.safetensors"
soubory = [
    ("QuantStack/Wan2.2-I2V-A14B-GGUF", f"HighNoise/{HI}", "unet"),
    ("QuantStack/Wan2.2-I2V-A14B-GGUF", f"LowNoise/{LO}", "unet"),
    ("Comfy-Org/Wan_2.1_ComfyUI_repackaged", "split_files/text_encoders/umt5_xxl_fp8_e4m3fn_scaled.safetensors", "text_encoders"),
    ("Comfy-Org/Wan_2.2_ComfyUI_Repackaged", "split_files/vae/wan_2.1_vae.safetensors", "vae"),
    ("Comfy-Org/Wan_2.2_ComfyUI_Repackaged", f"split_files/loras/{LHI}", "loras"),
    ("Comfy-Org/Wan_2.2_ComfyUI_Repackaged", f"split_files/loras/{LLO}", "loras"),
]
for repo, f, slozka in soubory:
    cil = f"{M}/{slozka}/{os.path.basename(f)}"
    if os.path.exists(cil): print("uz mam", cil); continue
    os.makedirs(os.path.dirname(cil), exist_ok=True)
    p = hf_hub_download(repo, f, local_dir="/tmp/hf"); shutil.move(p, cil); print("OK", cil)
import glob, json, time, urllib.request
from PIL import Image, ImageOps
vse = glob.glob(VSTUPY + "/*")
pj = [f for f in vse if f.endswith("prompts.json")]; assert pj, "chybi prompts.json"
D = os.path.dirname(pj[0]); clips = json.load(open(pj[0]))["clips"]
os.makedirs(f"{CU}/input", exist_ok=True)
for c in clips:
    Image.open(os.path.join(D, c["img"])).convert("RGB")
    ImageOps.fit(Image.open(os.path.join(D, c["img"])).convert("RGB"), (SIRKA, VYSKA), Image.LANCZOS).save(f"{CU}/input/{c['img']}.png")
print(len(clips), "klipu")
log = open("/tmp/comfy.log", "w")
srv = subprocess.Popen([sys.executable, "main.py", "--listen", "127.0.0.1", "--port", "8188", "--disable-auto-launch"], cwd=CU, stdout=log, stderr=subprocess.STDOUT)
for _ in range(180):
    try: urllib.request.urlopen("http://127.0.0.1:8188/system_stats"); break
    except Exception: time.sleep(2)
NEG = "static, frozen, blurry, subtitles, worst quality, low quality, jpeg artifacts, ugly, deformed face, morphing, extra fingers, bad hands, text, watermark"
def graf(c, seed):
    g = {}
    def n(i, t, **kw): g[str(i)] = {"class_type": t, "inputs": kw}; return str(i)
    hi = n(1, "UnetLoaderGGUF", unet_name=HI); lo = n(2, "UnetLoaderGGUF", unet_name=LO)
    hi = n(3, "LoraLoaderModelOnly", model=[hi, 0], lora_name=LHI, strength_model=1.0)
    lo = n(4, "LoraLoaderModelOnly", model=[lo, 0], lora_name=LLO, strength_model=1.0)
    hi = n(5, "ModelSamplingSD3", model=[hi, 0], shift=5.0); lo = n(6, "ModelSamplingSD3", model=[lo, 0], shift=5.0)
    clip = n(7, "CLIPLoader", clip_name="umt5_xxl_fp8_e4m3fn_scaled.safetensors", type="wan", device="default")
    pos = n(8, "CLIPTextEncode", clip=[clip, 0], text=c["prompt"]); neg = n(9, "CLIPTextEncode", clip=[clip, 0], text=NEG)
    vae = n(10, "VAELoader", vae_name="wan_2.1_vae.safetensors")
    img = n(11, "LoadImage", image=c["img"] + ".png")
    i2v = n(12, "WanImageToVideo", positive=[pos, 0], negative=[neg, 0], vae=[vae, 0], width=SIRKA, height=VYSKA, length=DELKA, batch_size=1, start_image=[img, 0])
    k1 = n(13, "KSamplerAdvanced", model=[hi, 0], add_noise="enable", noise_seed=seed, steps=4, cfg=1.0, sampler_name="euler", scheduler="simple",
           positive=[i2v, 0], negative=[i2v, 1], latent_image=[i2v, 2], start_at_step=0, end_at_step=2, return_with_leftover_noise="enable")
    k2 = n(14, "KSamplerAdvanced", model=[lo, 0], add_noise="disable", noise_seed=seed, steps=4, cfg=1.0, sampler_name="euler", scheduler="simple",
           positive=[i2v, 0], negative=[i2v, 1], latent_image=[k1, 0], start_at_step=2, end_at_step=10000, return_with_leftover_noise="disable")
    dec = n(15, "VAEDecode", samples=[k2, 0], vae=[vae, 0])
    n(16, "SaveImage", images=[dec, 0], filename_prefix=f"i2v/{c['out']}/f")
    return g
ids = {}
for i, c in enumerate(clips):
    req = urllib.request.Request("http://127.0.0.1:8188/prompt", data=json.dumps({"prompt": graf(c, SEED + i)}).encode(), headers={"Content-Type": "application/json"})
    try: ids[json.load(urllib.request.urlopen(req))["prompt_id"]] = c
    except urllib.error.HTTPError as e: print(e.read().decode()); raise
os.makedirs("/kaggle/working/vystupy", exist_ok=True)
hotove = set(); t0 = time.time()
while len(hotove) < len(ids) and srv.poll() is None:  # ceka na vsechny klipy
    time.sleep(30)
    for pid, c in ids.items():
        if pid in hotove: continue
        h = json.load(urllib.request.urlopen(f"http://127.0.0.1:8188/history/{pid}"))
        if pid in h:
            hotove.add(pid); st = h[pid].get("status", {}).get("status_str")
            fr = glob.glob(f"{CU}/output/i2v/{c['out']}/f_*.png")
            if fr:
                sh(f'ffmpeg -y -v error -framerate 16 -pattern_type glob -i "{CU}/output/i2v/{c["out"]}/f_*.png" -c:v libx264 -pix_fmt yuv420p -crf 17 /kaggle/working/vystupy/{c["out"]}.mp4')
            print(f"[{int(time.time()-t0)} s] {c['out']}: {st}, snimku {len(fr)}  ({len(hotove)}/{len(ids)})")
print(open("/tmp/comfy.log").read()[-3000:])