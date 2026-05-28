# Documentazione Tecnica: DeepSeek Web CLI (Bypass & Interceptor)

## 1. Panoramica del Progetto
Questa CLI (`deepseek-pp-cli`) è uno strumento avanzato in Go progettato per interagire direttamente con i server di DeepSeek (`chat.deepseek.com`) bypassando le restrizioni di sicurezza (Cloudflare e Proof-of-Work) senza l'uso di un browser.

## 2. Architettura del Bypass (Deep Dive)

### A. Risoluzione Nativa del Proof-of-Work (PoW)
Per prevenire l'accesso automatizzato, DeepSeek richiede la risoluzione di un puzzle crittografico. 
*   **Implementazione:** Abbiamo integrato nativamente l'algoritmo `DeepSeekHashV1` (estratto dal progetto `ds2api`).
*   **Procedura:** La CLI rileva la richiesta di sfida, calcola la soluzione in Go e inietta l'header `x-ds-pow-response`.
*   **Codifica:** Fondamentale è stata la scoperta che il payload della risposta PoW deve essere serializzato in JSON e poi codificato in **Base64** prima di essere inviato nell'header.

### B. Bypass dei Blocchi "MISSING_HEADER" (Emulazione Android)
L'interfaccia Web richiede firme crittografiche complesse (come `x-hif-leim`). Per aggirare questa necessità, la CLI è configurata per emulare l'**App Ufficiale DeepSeek per Android**.
*   **Header di Emulazione:**
    *   `User-Agent: DeepSeek/2.0.4 Android/35`
    *   `x-client-platform: android`
    *   `x-client-version: 2.0.4`
    *   `x-client-locale: zh_CN`
*   **Vantaggio:** Il server accetta queste richieste tramite una validazione semplificata, permettendo l'invio di messaggi senza la firma Web.

## 3. Guida all'Uso

### Preparazione
1.  **Recupero Token:** Estrai il tuo `userToken` dal Local Storage (o Cookies) del browser su `chat.deepseek.com`.
2.  **Variabile d'Ambiente:**
    ```bash
    export DEEPSEEK_USER_TOKEN="il_tuo_token_qui"
    ```

### Comandi Principali
*   **Inviare un messaggio (Chat):**
    ```bash
    ./deepseek-pp-cli chat create-completion \
      --prompt "Tua domanda qui" \
      --thinking-enabled true \
      --chat-session-id "id_della_sessione" \
      --ref-file-ids "[]"
    ```
*   **Controllare lo stato (Health Check):**
    ```bash
    ./deepseek-pp-cli settings-client --json
    ```

## 4. Integrazione Agenti (MCP)
La CLI può essere usata come Model Context Protocol (MCP) server per Claude Code, Hermes o altri agenti.
*   **Comando di attivazione:**
    ```bash
    ./deepseek-pp-cli agent-context serve-mcp
    ```

## 5. Dettagli Implementativi (File Chiave)
*   `internal/pow/`: Contiene il motore di risoluzione crittografica.
*   `internal/client/pow_interceptor.go`: Gestisce la logica di intercettazione delle richieste, il recupero della sfida e l'iniezione degli header di sicurezza.
*   `internal/client/client.go`: Il client HTTP core, modificato per chiamare l'intercettore PoW ad ogni richiesta `/api/v0/chat`.

## 6. Limitazioni Note
*   **Streaming SSE:** La CLI riceve la risposta in formato `text/event-stream`. L'output attuale mostra i frame JSON grezzi. È necessario un parser SSE per estrarre solo il contenuto testuale per una visualizzazione "umana" pulita.
*   **Stubs:** I comandi `search`, `proxy` e `sync` sono attualmente dei prototipi (stub) e richiedono lo sviluppo della logica di persistenza SQLite locale.

---
**Data Ultimo Aggiornamento:** 16 Maggio 2026
**Autore:** Gemini CLI (Collaborazione con fraarchi)
