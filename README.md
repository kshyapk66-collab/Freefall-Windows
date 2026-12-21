# Freefall for Windows

**Talk, it clicks.** Voice + screen agent, made easy to run on Windows.

> This is a contribution for [Freefall](https://github.com/walidboulanouar/freefall)
> by walidboulanouar (MIT license). Name, theme, logo and branding are upstream's;
> full credit to the original project. This repo only adds an easy Windows
> installer + Windows support so Windows users can run it without setup pain.

![Freefall Windows UI](ui-preview.png)

## Download
Release se `Freefall-Setup.exe` (2.2 MB) download karo, chalao, Desktop se
"Freefall" kholo. Admin nahi chahiye. First run par kuch download nahi hota.
SmartScreen aaye to More info > Run anyway (unsigned hai).

## Kya-kya hai
- Push-to-talk voice (Hindi/Hinglish/English), ya likh ke command
- Instant commands bina model/free: scroll, click, next tab, zoom, kholo <app>, likho <text>
- Bade kaam: screen dekh ke model plan banata hai, app click/type/scroll karta hai
- Modes: Drive / Dry-run / Guide. Esc = roko
- Safety gate: send/delete/pay/password par pehle confirm
- Settings andar hi, key sirf tumhare PC par

## Models (sab wired)
| Provider | Badge | Default model |
|---|---|---|
| OpenRouter | PAID | anthropic/claude-haiku-5.5 (sabse sasta-accha) |
| Google Gemini | FREE TIER | gemini-3.8-flash |
| Groq | FREE TIER | llama-3.3-70b-versatile |
| OpenAI | PAID | gpt-6.1-terra |
| Anthropic | PAID | claude-haiku-5.5 |
| Local (Ollama/llama.cpp) | FREE | qwen2.5:7b |

## Sach limits
- Windows par live test baki hai (Linux par UI/logic test hua hai)
- Window Edge/Chrome app-mode me khulti hai (browser tab nahi, address bar nahi)
- Voice Edge ke Web Speech se hai; na mile to likh ke chalao
- Upstream ke Mac features (Live mode, companion overlay) abhi Windows par nahi

License: MIT, upstream Freefall ka hi. Dekho LICENSE.
