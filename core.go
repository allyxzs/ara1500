// ARA 1500 — Consumer Rights Translator (Tradutor Jurídico · Direitos do
// Consumidor). Local, private, standard library only. Educational plain
// language: this does not replace a lawyer, public defender or Procon.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

const Accent = "#f59e0b"

const disclaimer = "Educational plain-language information only — this does not replace a lawyer, public defender, Procon or official court guidance, and is not legal advice for your specific case."

type Case struct {
	Situation string  `json:"situation"` // online_regret|defective_product|repair_delay|undue_charge|service_failure
	DaysSince int     `json:"days_since"`
	PriceBRL  float64 `json:"price_brl"`
	Channel   string  `json:"channel"` // online|store|phone
	Seller    string  `json:"seller"`
	Durable   bool    `json:"durable"`
}

type Rule struct {
	WindowDays int
	Right      map[string]string
	Action     map[string]string
}

var rules = map[string]Rule{
	"online_regret": {7,
		map[string]string{"en": "full refund including shipping (CDC art. 49 regret right for purchases outside the store)", "pt": "reembolso total incluindo frete (direito de arrependimento do CDC art. 49 em compra fora da loja)", "es": "reembolso total incluyendo envío (derecho de arrepentimiento del CDC art. 49 en compra fuera de la tienda)"},
		map[string]string{"en": "notify the seller in writing today and keep the protocol number", "pt": "avise o vendedor por escrito hoje e guarde o número de protocolo", "es": "avise al vendedor por escrito hoy y guarde el número de protocolo"}},
	"defective_product": {90,
		map[string]string{"en": "complain about the defect; supplier generally has up to 30 days to fix it, then you may choose replacement, refund or proportional discount (CDC art. 18)", "pt": "reclamar do defeito; o fornecedor em geral tem até 30 dias para consertar, depois você pode escolher troca, reembolso ou desconto proporcional (CDC art. 18)", "es": "reclamar por el defecto; el proveedor en general tiene hasta 30 días para repararlo, luego puede elegir reemplazo, reembolso o descuento proporcional (CDC art. 18)"},
		map[string]string{"en": "deliver the product with receipt and get a dated service order", "pt": "entregue o produto com a nota e pegue ordem de serviço datada", "es": "entregue el producto con recibo y obtenga orden de servicio fechada"}},
	"repair_delay": {30,
		map[string]string{"en": "if repair passes 30 days without solution, you may choose replacement, full refund or proportional discount (CDC art. 18 §1)", "pt": "se o reparo passar de 30 dias sem solução, você pode escolher troca, reembolso total ou desconto proporcional (CDC art. 18 §1)", "es": "si la reparación supera 30 días sin solución, puede elegir reemplazo, reembolso total o descuento proporcional (CDC art. 18 §1)"},
		map[string]string{"en": "demand your chosen option in writing, citing the service-order date", "pt": "exija por escrito a opção escolhida, citando a data da ordem de serviço", "es": "exija por escrito la opción elegida, citando la fecha de la orden de servicio"}},
	"undue_charge": {1825,
		map[string]string{"en": "undue charge may be refunded in double the amount overpaid, absent justifiable mistake (CDC art. 42)", "pt": "cobrança indevida pode ser devolvida em dobro do valor pago a mais, salvo engano justificável (CDC art. 42)", "es": "el cobro indebido puede devolverse al doble del monto pagado de más, salvo error justificable (CDC art. 42)"},
		map[string]string{"en": "send the bill + proof of payment and ask for the double refund calculation", "pt": "envie a fatura + comprovante e peça o cálculo da devolução em dobro", "es": "envíe la factura + comprobante y pida el cálculo de la devolución al doble"}},
	"service_failure": {90,
		map[string]string{"en": "service defect: demand re-performance, proportional discount or refund (CDC art. 20)", "pt": "defeito de serviço: exigir reexecução, desconto proporcional ou reembolso (CDC art. 20)", "es": "defecto de servicio: exigir reejecución, descuento proporcional o reembolso (CDC art. 20)"},
		map[string]string{"en": "describe the failure with dates/photos and set a written deadline", "pt": "descreva a falha com datas/fotos e fixe prazo por escrito", "es": "describa la falla con fechas/fotos y fije plazo por escrito"}},
}

type Result struct {
	Agent       string            `json:"agente"`
	Situation   string            `json:"situation"`
	WindowDays  int               `json:"window_days"`
	DaysSince   int               `json:"days_since"`
	DaysLeft    int               `json:"days_left"`
	WindowOpen  bool              `json:"window_open"`
	PriceBRL    float64           `json:"price_brl"`
	Right       map[string]string `json:"right_plain_language"`
	NextStep    map[string]string `json:"next_step"`
	Message     map[string]string `json:"message_to_seller"`
	Evidence    []string          `json:"evidence_checklist"`
	Disclaimer  string            `json:"disclaimer"`
}

func Explain(c Case) (Result, error) {
	rule, ok := rules[c.Situation]
	if !ok {
		return Result{}, fmt.Errorf("unknown situation %q (online_regret|defective_product|repair_delay|undue_charge|service_failure)", c.Situation)
	}
	if c.DaysSince < 0 {
		return Result{}, fmt.Errorf("days_since must be >= 0")
	}
	window := rule.WindowDays
	if c.Situation == "defective_product" && !c.Durable {
		window = 30 // non-durable goods: 30-day complaint window (CDC art. 26)
	}
	left := window - c.DaysSince
	seller := c.Seller
	if seller == "" {
		seller = "seller"
	}
	msg := map[string]string{
		"en": fmt.Sprintf("Hello %s, about my purchase of R$ %.2f (%d days ago): I am exercising my consumer right — %s. Please confirm the solution and deadline in writing, with a protocol number. Thank you.", seller, c.PriceBRL, c.DaysSince, rule.Right["en"]),
		"pt": fmt.Sprintf("Olá %s, sobre minha compra de R$ %.2f (há %d dias): estou exercendo meu direito de consumidor — %s. Por favor confirme a solução e o prazo por escrito, com número de protocolo. Obrigado(a).", seller, c.PriceBRL, c.DaysSince, rule.Right["pt"]),
		"es": fmt.Sprintf("Hola %s, sobre mi compra de R$ %.2f (hace %d días): estoy ejerciendo mi derecho de consumidor — %s. Por favor confirme la solución y el plazo por escrito, con número de protocolo. Gracias.", seller, c.PriceBRL, c.DaysSince, rule.Right["es"]),
	}
	return Result{
		Agent: "ara1500", Situation: c.Situation, WindowDays: window,
		DaysSince: c.DaysSince, DaysLeft: left, WindowOpen: left >= 0,
		PriceBRL: c.PriceBRL, Right: rule.Right, NextStep: rule.Action,
		Message: msg,
		Evidence: []string{"receipt/invoice (nota fiscal)", "protocol numbers", "dated photos/screenshots", "written messages with the seller"},
		Disclaimer: disclaimer,
	}, nil
}

func DemoCase() Case {
	return Case{Situation: "online_regret", DaysSince: 3, PriceBRL: 899, Channel: "online", Seller: "Loja Exemplo"}
}

func AnalyzeJSON(raw []byte) ([]byte, error) {
	var c Case
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	r, err := Explain(c)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(r, "", "  ")
}

func DemoJSON() ([]byte, error) {
	r, err := Explain(DemoCase())
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(r, "", "  ")
}

var titles = map[string]string{
	"en": "ARA 1500 — Consumer Rights Translator (demo, 2026-12-18)",
	"pt": "ARA 1500 — Tradutor Jurídico · Direitos do Consumidor (demo, 2026-12-18)",
	"es": "ARA 1500 — Traductor Jurídico · Derechos del Consumidor (demo, 2026-12-18)",
}

func text(r Result, lang string) string {
	open := map[string]string{"en": "OPEN", "pt": "ABERTA", "es": "ABIERTA"}[lang]
	closed := map[string]string{"en": "CLOSED (check hidden-defect/exception rules with a professional)", "pt": "FECHADA (confira defeito oculto/exceções com profissional)", "es": "CERRADA (verifique defecto oculto/excepciones con un profesional)"}[lang]
	state := closed
	if r.WindowOpen {
		state = open
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", titles[lang])
	win := map[string]string{"en": "window", "pt": "janela", "es": "ventana"}[lang]
	fmt.Fprintf(&b, "- %s: %s %s, %d of %d days left -> %s\n", r.Situation, win, state, r.DaysLeft, r.WindowDays, r.Right[lang])
	fmt.Fprintf(&b, "- next: %s\n", r.NextStep[lang])
	fmt.Fprintf(&b, "- message: %s\n", r.Message[lang])
	fmt.Fprintf(&b, "- evidence: %s\n", strings.Join(r.Evidence, "; "))
	fmt.Fprintf(&b, "! %s\n", disclaimer)
	return b.String()
}

func DemoText(lang string) string {
	r, _ := Explain(DemoCase())
	return text(r, lang)
}

func AnalyzeText(raw []byte, lang string) (string, error) {
	var c Case
	if err := json.Unmarshal(raw, &c); err != nil {
		return "", fmt.Errorf("invalid JSON: %w", err)
	}
	r, err := Explain(c)
	if err != nil {
		return "", err
	}
	return text(r, lang), nil
}

func ChartData() (string, []string, []float64, string) {
	return "ARA 1500 — classic CDC windows (days)",
		[]string{"online regret", "non-durable defect", "durable defect", "repair limit"},
		[]float64{7, 30, 90, 30}, "days"
}
