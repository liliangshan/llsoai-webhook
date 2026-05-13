package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Config struct {
	HTTP HTTPConfig `json:"http"`
	SMTP SMTPConfig `json:"smtp"`
	Mail MailConfig `json:"mail"`
}

type HTTPConfig struct {
	Address       string `json:"address"`
	WebhookSecret string `json:"webhook_secret"`
}

type SMTPConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
	UseTLS   bool   `json:"use_tls"`
}

type MailConfig struct {
	To       []string `json:"to"`
	Cc       []string `json:"cc,omitempty"`
	Bcc      []string `json:"bcc,omitempty"`
	Language string   `json:"language"`
}

type SendMailRequest struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
	HTML    bool   `json:"html,omitempty"`
}

type WebhookRequest struct {
	ProtocolVersion       string            `json:"protocolVersion"`
	Type                  string            `json:"type"`
	MessageID             string            `json:"messageId"`
	EventID               string            `json:"eventId"`
	EventSeq              int               `json:"eventSeq"`
	SessionID             string            `json:"sessionId"`
	RequestID             string            `json:"requestId"`
	WorkspaceID           string            `json:"workspaceId"`
	InstanceID            string            `json:"instanceId"`
	Timestamp             string            `json:"timestamp"`
	Source                string            `json:"source"`
	WorkspaceFolders      []WorkspaceFolder `json:"workspaceFolders"`
	ActiveWorkspaceFolder string            `json:"activeWorkspaceFolder"`
	Payload               WebhookPayload    `json:"payload"`
}

type WorkspaceFolder struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	IsPrimary bool   `json:"isPrimary"`
}

type WebhookPayload struct {
	Message         json.RawMessage `json:"message"`
	Text            string          `json:"text"`
	DeliveryAttempt int             `json:"deliveryAttempt"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type SuccessResponse struct {
	Message string `json:"message"`
}

func main() {
	cfg := parseConfigFromFlags()

	if err := cfg.validate(); err != nil {
		log.Fatalf("配置校验失败：%v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/send", sendMailHandler(cfg))

	server := &http.Server{
		Addr:              cfg.HTTP.Address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("收到退出信号，正在关闭服务...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("服务关闭错误：%v", err)
		}
	}()

	log.Printf("邮件服务已启动，监听地址：%s", cfg.HTTP.Address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("服务启动失败：%v", err)
	}
}

func parseConfigFromFlags() Config {
	var cfg Config
	var to string
	var cc string
	var bcc string

	flag.StringVar(&cfg.HTTP.Address, "http-address", ":8080", "HTTP 监听地址")
	flag.StringVar(&cfg.HTTP.WebhookSecret, "webhook-secret", "", "Webhook HMAC 签名密钥")
	flag.StringVar(&cfg.SMTP.Host, "smtp-host", "", "SMTP 服务器地址")
	flag.IntVar(&cfg.SMTP.Port, "smtp-port", 587, "SMTP 服务器端口")
	flag.StringVar(&cfg.SMTP.Username, "smtp-username", "", "SMTP 用户名")
	flag.StringVar(&cfg.SMTP.Password, "smtp-password", "", "SMTP 密码")
	flag.StringVar(&cfg.SMTP.From, "smtp-from", "", "邮件发件人")
	flag.BoolVar(&cfg.SMTP.UseTLS, "smtp-use-tls", true, "是否启用 STARTTLS")
	flag.StringVar(&to, "mail-to", "", "固定收件人，多个用英文逗号分隔")
	flag.StringVar(&cc, "mail-cc", "", "固定抄送人，多个用英文逗号分隔")
	flag.StringVar(&bcc, "mail-bcc", "", "固定密送人，多个用英文逗号分隔")
	flag.StringVar(&cfg.Mail.Language, "mail-language", "en", "邮件语言，可选值：zh-cn、en、zh-tw、ja、ko、fr、de")
	flag.Parse()

	cfg.Mail.To = splitAddressList(to)
	cfg.Mail.Cc = splitAddressList(cc)
	cfg.Mail.Bcc = splitAddressList(bcc)

	return cfg
}

func splitAddressList(value string) []string {
	items := strings.Split(value, ",")
	addresses := make([]string, 0, len(items))
	for _, item := range items {
		address := strings.TrimSpace(item)
		if address != "" {
			addresses = append(addresses, address)
		}
	}
	return addresses
}

func (cfg Config) validate() error {
	if strings.TrimSpace(cfg.HTTP.Address) == "" {
		return errors.New("http-address 不能为空")
	}
	if strings.TrimSpace(cfg.HTTP.WebhookSecret) == "" {
		return errors.New("webhook-secret 不能为空")
	}
	if strings.TrimSpace(cfg.SMTP.Host) == "" {
		return errors.New("smtp-host 不能为空")
	}
	if cfg.SMTP.Port <= 0 || cfg.SMTP.Port > 65535 {
		return errors.New("smtp-port 必须在有效端口范围内")
	}
	if strings.TrimSpace(cfg.SMTP.From) == "" {
		return errors.New("smtp-from 不能为空")
	}
	if _, err := mail.ParseAddress(cfg.SMTP.From); err != nil {
		return fmt.Errorf("smtp-from 格式错误：%w", err)
	}
	if err := cfg.Mail.validate(); err != nil {
		return err
	}
	return nil
}

func (cfg MailConfig) validate() error {
	if len(cfg.To) == 0 {
		return errors.New("mail-to 不能为空")
	}
	if !isSupportedMailLanguage(cfg.Language) {
		return errors.New("mail-language 仅支持 zh-cn、en、zh-tw、ja、ko、fr、de")
	}

	allRecipients := append(append([]string{}, cfg.To...), cfg.Cc...)
	allRecipients = append(allRecipients, cfg.Bcc...)
	for _, address := range allRecipients {
		if _, err := mail.ParseAddress(address); err != nil {
			return fmt.Errorf("配置中的收件人地址格式错误：%s", address)
		}
	}

	return nil
}

func isSupportedMailLanguage(language string) bool {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "zh-cn", "en", "zh-tw", "ja", "ko", "fr", "de":
		return true
	default:
		return false
	}
}

func sendMailHandler(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		log.Printf("收到请求：method=%s path=%s remote=%s", r.Method, r.URL.Path, r.RemoteAddr)

		if r.Method != http.MethodPost {
			log.Printf("拒绝请求：仅支持 POST 请求，当前 method=%s remote=%s", r.Method, r.RemoteAddr)
			writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "仅支持 POST 请求"})
			return
		}

		body, err := readWebhookBody(w, r)
		if err != nil {
			log.Printf("读取请求体失败：remote=%s error=%v", r.RemoteAddr, err)
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}
		log.Printf("已读取请求体：remote=%s bytes=%d", r.RemoteAddr, len(body))
		log.Printf("完整请求体：\n%s", prettyJSONForLog(body))

		if err := validateWebhookRequest(r, body, cfg.HTTP.WebhookSecret); err != nil {
			log.Printf("Webhook 校验失败：remote=%s event=%s id=%s error=%v", r.RemoteAddr, r.Header.Get("Webhook-Event"), r.Header.Get("Webhook-Id"), err)
			writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
			return
		}
		log.Printf("Webhook 校验通过：remote=%s event=%s id=%s", r.RemoteAddr, r.Header.Get("Webhook-Event"), r.Header.Get("Webhook-Id"))

		var webhookReq WebhookRequest
		decoder := json.NewDecoder(bytes.NewReader(body))
		if err := decoder.Decode(&webhookReq); err != nil {
			log.Printf("请求体解析失败：remote=%s error=%v", r.RemoteAddr, err)
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "请求体格式错误：" + err.Error()})
			return
		}
		log.Printf("请求体解析完成：type=%s eventId=%s workspaceId=%s", webhookReq.Type, webhookReq.EventID, webhookReq.WorkspaceID)

		req, err := webhookReq.toMailRequest(cfg.Mail.Language)
		if err != nil {
			log.Printf("生成邮件内容失败：type=%s eventId=%s error=%v", webhookReq.Type, webhookReq.EventID, err)
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}

		if err := req.validate(); err != nil {
			log.Printf("邮件内容校验失败：type=%s eventId=%s error=%v", webhookReq.Type, webhookReq.EventID, err)
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}
		log.Printf("开始发送邮件：subject=%q to=%s cc=%s bcc=%s", req.Subject, strings.Join(cfg.Mail.To, ","), strings.Join(cfg.Mail.Cc, ","), strings.Join(cfg.Mail.Bcc, ","))

		if err := sendMail(cfg.SMTP, cfg.Mail, req); err != nil {
			log.Printf("发送邮件失败：subject=%q error=%v", req.Subject, err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "发送邮件失败"})
			return
		}
		log.Printf("已发送邮件：subject=%q to=%s", req.Subject, strings.Join(cfg.Mail.To, ","))

		writeJSON(w, http.StatusOK, SuccessResponse{Message: "邮件发送成功"})
	}
}

func (req WebhookRequest) toMailRequest(language string) (SendMailRequest, error) {
	if strings.TrimSpace(req.Type) == "" {
		return SendMailRequest{}, errors.New("type 不能为空")
	}

	messageText := strings.TrimSpace(req.Payload.Text)
	messageBody := ""
	if messageText != "" {
		messageBody = messageText
	} else {
		if len(req.Payload.Message) == 0 || string(req.Payload.Message) == "null" {
			return SendMailRequest{}, errors.New("payload.text 或 payload.message 不能为空")
		}

		body, err := formatJSON(req.Payload.Message)
		if err != nil {
			return SendMailRequest{}, fmt.Errorf("payload.message 格式错误：%w", err)
		}
		messageBody = body
	}

	activeWorkspaceFolder := strings.TrimSpace(req.ActiveWorkspaceFolder)
	if activeWorkspaceFolder == "" {
		activeWorkspaceFolder = "-"
	}
	labels := buildMailLabels(language)

	mailBody := strings.Builder{}
	mailBody.WriteString(labels.EventInfo)
	mailBody.WriteString("\n")
	mailBody.WriteString("\n")
	writeMailLine(&mailBody, labels.ProtocolVersion, req.ProtocolVersion)
	writeMailLine(&mailBody, labels.EventType, req.Type)
	writeMailLine(&mailBody, labels.MessageID, req.MessageID)
	writeMailLine(&mailBody, labels.EventID, req.EventID)
	writeMailLine(&mailBody, labels.EventSeq, strconv.Itoa(req.EventSeq))
	writeMailLine(&mailBody, labels.SessionID, req.SessionID)
	writeMailLine(&mailBody, labels.RequestID, req.RequestID)
	writeMailLine(&mailBody, labels.WorkspaceID, req.WorkspaceID)
	writeMailLine(&mailBody, labels.InstanceID, req.InstanceID)
	writeMailLine(&mailBody, labels.Time, req.Timestamp)
	writeMailLine(&mailBody, labels.Source, req.Source)
	writeMailLine(&mailBody, labels.CurrentWorkspace, req.ActiveWorkspaceFolder)
	writeMailLine(&mailBody, labels.DeliveryAttempt, strconv.Itoa(req.Payload.DeliveryAttempt))
	mailBody.WriteString("\n")
	mailBody.WriteString(labels.WorkspaceFolders)
	mailBody.WriteString("\n")
	for _, folder := range req.WorkspaceFolders {
		primaryText := labels.No
		if folder.IsPrimary {
			primaryText = labels.Yes
		}
		fmt.Fprintf(&mailBody, "- %s: %s, %s: %s, %s: %s\n", labels.Name, folder.Name, labels.Path, folder.Path, labels.Primary, primaryText)
	}
	mailBody.WriteString("\n")
	mailBody.WriteString(labels.EventText)
	mailBody.WriteString("\n")
	mailBody.WriteString(messageBody)
	mailBody.WriteString("\n")

	return SendMailRequest{
		Subject: buildMailSubject(language, activeWorkspaceFolder),
		Body:    mailBody.String(),
		HTML:    false,
	}, nil
}

func buildMailSubject(language string, activeWorkspaceFolder string) string {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "zh-cn":
		return fmt.Sprintf("LLSOAIHOOK：当前工作区：%s 内容已完成", activeWorkspaceFolder)
	case "zh-tw":
		return fmt.Sprintf("LLSOAIHOOK：目前工作區：%s 內容已完成", activeWorkspaceFolder)
	case "ja":
		return fmt.Sprintf("LLSOAIHOOK: 現在のワークスペース: %s コンテンツが完了しました", activeWorkspaceFolder)
	case "ko":
		return fmt.Sprintf("LLSOAIHOOK: 현재 작업 영역: %s 콘텐츠 완료", activeWorkspaceFolder)
	case "fr":
		return fmt.Sprintf("LLSOAIHOOK: Espace de travail actuel: %s Contenu terminé", activeWorkspaceFolder)
	case "de":
		return fmt.Sprintf("LLSOAIHOOK: Aktueller Arbeitsbereich: %s Inhalt abgeschlossen", activeWorkspaceFolder)
	default:
		return fmt.Sprintf("LLSOAIHOOK: Current workspace: %s Content completed", activeWorkspaceFolder)
	}
}

type MailLabels struct {
	EventInfo        string
	ProtocolVersion  string
	EventType        string
	MessageID        string
	EventID          string
	EventSeq         string
	SessionID        string
	RequestID        string
	WorkspaceID      string
	InstanceID       string
	Time             string
	Source           string
	CurrentWorkspace string
	DeliveryAttempt  string
	WorkspaceFolders string
	Name             string
	Path             string
	Primary          string
	Yes              string
	No               string
	EventText        string
}

func buildMailLabels(language string) MailLabels {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "zh-cn":
		return MailLabels{EventInfo: "Webhook 事件信息", ProtocolVersion: "协议版本", EventType: "事件类型", MessageID: "消息编号", EventID: "事件编号", EventSeq: "事件序号", SessionID: "会话编号", RequestID: "请求编号", WorkspaceID: "工作区编号", InstanceID: "实例编号", Time: "时间", Source: "来源", CurrentWorkspace: "当前工作区", DeliveryAttempt: "投递次数", WorkspaceFolders: "工作区目录", Name: "名称", Path: "路径", Primary: "主目录", Yes: "是", No: "否", EventText: "事件文本"}
	case "zh-tw":
		return MailLabels{EventInfo: "Webhook 事件資訊", ProtocolVersion: "協定版本", EventType: "事件類型", MessageID: "訊息編號", EventID: "事件編號", EventSeq: "事件序號", SessionID: "工作階段編號", RequestID: "請求編號", WorkspaceID: "工作區編號", InstanceID: "實例編號", Time: "時間", Source: "來源", CurrentWorkspace: "目前工作區", DeliveryAttempt: "投遞次數", WorkspaceFolders: "工作區目錄", Name: "名稱", Path: "路徑", Primary: "主要目錄", Yes: "是", No: "否", EventText: "事件文字"}
	case "ja":
		return MailLabels{EventInfo: "Webhook イベント情報", ProtocolVersion: "プロトコルバージョン", EventType: "イベントタイプ", MessageID: "メッセージＩＤ", EventID: "イベントＩＤ", EventSeq: "イベント番号", SessionID: "セッションＩＤ", RequestID: "リクエストＩＤ", WorkspaceID: "ワークスペースＩＤ", InstanceID: "インスタンスＩＤ", Time: "時刻", Source: "ソース", CurrentWorkspace: "現在のワークスペース", DeliveryAttempt: "配信試行回数", WorkspaceFolders: "ワークスペースフォルダー", Name: "名前", Path: "パス", Primary: "プライマリ", Yes: "はい", No: "いいえ", EventText: "イベントテキスト"}
	case "ko":
		return MailLabels{EventInfo: "Webhook 이벤트 정보", ProtocolVersion: "프로토콜 버전", EventType: "이벤트 유형", MessageID: "메시지 아이디", EventID: "이벤트 아이디", EventSeq: "이벤트 순서", SessionID: "세션 아이디", RequestID: "요청 아이디", WorkspaceID: "작업 영역 아이디", InstanceID: "인스턴스 아이디", Time: "시간", Source: "소스", CurrentWorkspace: "현재 작업 영역", DeliveryAttempt: "전송 시도 횟수", WorkspaceFolders: "작업 영역 폴더", Name: "이름", Path: "경로", Primary: "기본", Yes: "예", No: "아니요", EventText: "이벤트 텍스트"}
	case "fr":
		return MailLabels{EventInfo: "Informations de l’événement Webhook", ProtocolVersion: "Version du protocole", EventType: "Type d’événement", MessageID: "Identifiant du message", EventID: "Identifiant de l’événement", EventSeq: "Séquence de l’événement", SessionID: "Identifiant de session", RequestID: "Identifiant de requête", WorkspaceID: "Identifiant de l’espace de travail", InstanceID: "Identifiant d’instance", Time: "Heure", Source: "Source", CurrentWorkspace: "Espace de travail actuel", DeliveryAttempt: "Tentative de livraison", WorkspaceFolders: "Dossiers de l’espace de travail", Name: "Nom", Path: "Chemin", Primary: "Principal", Yes: "Oui", No: "Non", EventText: "Texte de l’événement"}
	case "de":
		return MailLabels{EventInfo: "Webhook Ereignisinformationen", ProtocolVersion: "Protokollversion", EventType: "Ereignistyp", MessageID: "Nachrichtenkennung", EventID: "Ereigniskennung", EventSeq: "Ereignisreihenfolge", SessionID: "Sitzungskennung", RequestID: "Anforderungskennung", WorkspaceID: "Arbeitsbereichskennung", InstanceID: "Instanzkennung", Time: "Zeit", Source: "Quelle", CurrentWorkspace: "Aktueller Arbeitsbereich", DeliveryAttempt: "Zustellversuch", WorkspaceFolders: "Arbeitsbereichsordner", Name: "Name", Path: "Pfad", Primary: "Primär", Yes: "Ja", No: "Nein", EventText: "Ereignistext"}
	default:
		return MailLabels{EventInfo: "Webhook event information", ProtocolVersion: "Protocol version", EventType: "Event type", MessageID: "Message ID", EventID: "Event ID", EventSeq: "Event sequence", SessionID: "Session ID", RequestID: "Request ID", WorkspaceID: "Workspace ID", InstanceID: "Instance ID", Time: "Time", Source: "Source", CurrentWorkspace: "Current workspace", DeliveryAttempt: "Delivery attempt", WorkspaceFolders: "Workspace folders", Name: "Name", Path: "Path", Primary: "Primary", Yes: "Yes", No: "No", EventText: "Event text"}
	}
}

func formatJSON(data []byte) (string, error) {
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return "", err
	}

	formatted, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return "", err
	}

	return string(formatted), nil
}

func prettyJSONForLog(data []byte) string {
	formatted, err := formatJSON(data)
	if err != nil {
		return string(data)
	}

	return formatted
}

func writeMailLine(builder *strings.Builder, key string, value string) {
	if strings.TrimSpace(value) == "" {
		value = "-"
	}
	builder.WriteString(key)
	builder.WriteString("：")
	builder.WriteString(value)
	builder.WriteString("\n")
}

func readWebhookBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	reader := http.MaxBytesReader(w, r.Body, 1024*1024)
	defer reader.Close()

	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("读取请求体失败：%w", err)
	}
	if len(body) == 0 {
		return nil, errors.New("请求体不能为空")
	}

	return body, nil
}

func validateWebhookRequest(r *http.Request, body []byte, secret string) error {
	contentType := r.Header.Get("Content-Type")
	mediaType := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	if mediaType != "application/json" {
		return errors.New("Content-Type 必须为 application/json")
	}
	if strings.TrimSpace(r.Header.Get("Webhook-Id")) == "" {
		return errors.New("缺少 Webhook-Id 请求头")
	}
	if strings.TrimSpace(r.Header.Get("Webhook-Event")) == "" {
		return errors.New("缺少 Webhook-Event 请求头")
	}

	timestamp := strings.TrimSpace(r.Header.Get("Webhook-Timestamp"))
	if timestamp == "" {
		return errors.New("缺少 Webhook-Timestamp 请求头")
	}
	ts, _ := strconv.ParseInt(timestamp, 10, 64)
	if math.Abs(float64(time.Now().Unix()-ts)) > 300 {
		return errors.New("Webhook-Timestamp 超出允许的时间窗（±5分钟）")
	}

	signatureHeader := strings.TrimSpace(r.Header.Get("Webhook-Signature"))
	if signatureHeader == "" {
		return errors.New("缺少 Webhook-Signature 请求头")
	}

	return validateWebhookSignature(signatureHeader, timestamp, body, secret)
}

func validateWebhookSignature(signatureHeader string, timestamp string, body []byte, secret string) error {
	values := strings.Split(signatureHeader, ",")
	parsed := make(map[string]string, len(values))
	for _, value := range values {
		parts := strings.SplitN(strings.TrimSpace(value), "=", 2)
		if len(parts) == 2 {
			parsed[parts[0]] = parts[1]
		}
	}

	headerTimestamp := parsed["t"]
	if headerTimestamp == "" {
		return errors.New("Webhook-Signature 缺少 t")
	}
	if headerTimestamp != timestamp {
		return errors.New("Webhook-Signature 中的 t 与 Webhook-Timestamp 不一致")
	}

	providedSignature := parsed["v1"]
	if providedSignature == "" {
		return errors.New("Webhook-Signature 缺少 v1")
	}

	expectedSignature := buildWebhookSignature(timestamp, body, secret)
	providedBytes, err := hex.DecodeString(providedSignature)
	if err != nil {
		return errors.New("Webhook-Signature 中的 v1 不是有效十六进制字符串")
	}
	expectedBytes, err := hex.DecodeString(expectedSignature)
	if err != nil {
		return errors.New("服务端签名生成失败")
	}
	if !hmac.Equal(providedBytes, expectedBytes) {
		return errors.New("Webhook-Signature 校验失败")
	}

	return nil
}

func buildWebhookSignature(timestamp string, body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func (req SendMailRequest) validate() error {
	if strings.TrimSpace(req.Subject) == "" {
		return errors.New("subject 不能为空")
	}
	if strings.TrimSpace(req.Body) == "" {
		return errors.New("body 不能为空")
	}

	return nil
}

func sendMail(cfg SMTPConfig, mailCfg MailConfig, req SendMailRequest) error {
	address := net.JoinHostPort(cfg.Host, fmt.Sprintf("%d", cfg.Port))
	recipients := append(append([]string{}, mailCfg.To...), mailCfg.Cc...)
	recipients = append(recipients, mailCfg.Bcc...)
	message := buildMessage(cfg.From, mailCfg, req)

	var auth smtp.Auth
	if cfg.Username != "" || cfg.Password != "" {
		auth = smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	}

	if cfg.UseTLS {
		if cfg.Port == 465 {
			return sendMailWithImplicitTLS(address, cfg.Host, auth, cfg.From, recipients, message)
		}
		return sendMailWithStartTLS(address, cfg.Host, auth, cfg.From, recipients, message)
	}

	return smtp.SendMail(address, auth, cfg.From, recipients, message)
}

func sendMailWithImplicitTLS(address string, host string, auth smtp.Auth, from string, to []string, message []byte) error {
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp", address, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	if err != nil {
		return fmt.Errorf("隐式 TLS 连接失败：%w", err)
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer client.Close()

	if auth != nil {
		if ok, _ := client.Extension("AUTH"); ok {
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("SMTP 认证失败：%w", err)
			}
		}
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("设置发件人失败：%w", err)
	}
	for _, address := range to {
		if err := client.Rcpt(address); err != nil {
			return fmt.Errorf("设置收件人失败：%w", err)
		}
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("开始发送邮件正文失败：%w", err)
	}
	if _, err := writer.Write(message); err != nil {
		writer.Close()
		return fmt.Errorf("写入邮件正文失败：%w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("结束邮件正文失败：%w", err)
	}

	return client.Quit()
}

func sendMailWithStartTLS(address string, host string, auth smtp.Auth, from string, to []string, message []byte) error {
	conn, err := net.DialTimeout("tcp", address, 10*time.Second)
	if err != nil {
		return err
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("STARTTLS 升级失败：%w", err)
		}
	} else {
		return errors.New("SMTP 服务器不支持 STARTTLS，请检查配置或使用支持 STARTTLS 的端口")
	}

	if auth != nil {
		if ok, _ := client.Extension("AUTH"); ok {
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("SMTP 认证失败：%w", err)
			}
		}
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("设置发件人失败：%w", err)
	}
	for _, address := range to {
		if err := client.Rcpt(address); err != nil {
			return fmt.Errorf("设置收件人失败：%w", err)
		}
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("开始发送邮件正文失败：%w", err)
	}
	if _, err := writer.Write(message); err != nil {
		writer.Close()
		return fmt.Errorf("写入邮件正文失败：%w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("结束邮件正文失败：%w", err)
	}

	return client.Quit()
}

func buildMessage(from string, mailCfg MailConfig, req SendMailRequest) []byte {
	var buf bytes.Buffer
	contentType := "text/plain; charset=UTF-8"
	if req.HTML {
		contentType = "text/html; charset=UTF-8"
	}

	writeHeader(&buf, "From", from)
	writeHeader(&buf, "To", strings.Join(mailCfg.To, ", "))
	if len(mailCfg.Cc) > 0 {
		writeHeader(&buf, "Cc", strings.Join(mailCfg.Cc, ", "))
	}
	writeHeader(&buf, "Subject", mime.QEncoding.Encode("UTF-8", req.Subject))
	writeHeader(&buf, "MIME-Version", "1.0")
	writeHeader(&buf, "Content-Type", contentType)
	writeHeader(&buf, "Content-Transfer-Encoding", "base64")
	buf.WriteString("\r\n")

	encodedBody := base64.StdEncoding.EncodeToString([]byte(req.Body))
	for len(encodedBody) > 76 {
		buf.WriteString(encodedBody[:76])
		buf.WriteString("\r\n")
		encodedBody = encodedBody[76:]
	}
	buf.WriteString(encodedBody)
	buf.WriteString("\r\n")

	return buf.Bytes()
}

func writeHeader(buf *bytes.Buffer, key string, value string) {
	buf.WriteString(key)
	buf.WriteString(": ")
	buf.WriteString(value)
	buf.WriteString("\r\n")
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("响应写入失败：%v", err)
	}
}
