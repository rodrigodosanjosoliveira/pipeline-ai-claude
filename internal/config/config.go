// Portado de github.com/rodrigodosanjosoliveira/pipeline-ai/internal/config/config.go @ 0eac73a (MIT).
// Alterações: arquivo .pipeline-claude.json e DisallowUnknownFields (TD-14); v1 só
// api + postgres, git_provider github|gitlab (TD-07); casamento de padrão sobre
// caminho relativo e sem diferenciar caixa, IsNoAgent (TD-09, TD-10); auto_flags e
// FlagsTriggeredBy (TD-13); report_schema (TD-12); sensors; validação de caminhos
// e nomes; erro de acesso no Find não vira "não encontrado" (TD-08); módulo
// repetido em enabled_modules recusado (TD-28); report_schema.flag_front (TD-30);
// report_writers (TD-35); sensors[].timeout e sensors[].on_demand (TD-47);
// project_type monorepo e database document|none (TD-51); agent_models e
// CoreAgents (TD-59).

// Package config carrega a configuração do toolkit a partir do arquivo
// .pipeline-claude.json na raiz do projeto.
//
// A configuração fica no projeto, e não no binário: caminhos protegidos,
// agentes editores, esquema de report e flags variam por projeto. Um binário
// único atende a todos.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"regexp/syntax"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
)

// FileName é o nome do arquivo de configuração, procurado na raiz do projeto.
const FileName = ".pipeline-claude.json"

// ErrNotFound indica que nenhum arquivo de configuração foi encontrado a partir
// do diretório informado até a raiz do filesystem.
var ErrNotFound = errors.New("config: " + FileName + " não encontrado")

// Modules é o catálogo de módulos opcionais aceitos em enabled_modules.
var Modules = map[string]bool{
	"data-model":         true,
	"migration-reviewer": true,
	"query-performance":  true,
	"release-ops":        true,
	"agent-auditor":      true,
	"context-loader":     true,
	"tenant-isolation":   true,
}

// CoreAgents são os subagentes do núcleo, gerenciados pelo toolkit em todo
// projeto (TD-26). Com os de Modules, são os únicos aceitos em agent_models.
var CoreAgents = []string{
	"architecture-guardrails", "code-reviewer", "dev-implementation", "docs-update",
	"git-delivery", "pm-triage", "qa-validation", "security-review",
	"supply-chain-review", "test-writer",
}

// MaxModelLen é o tamanho máximo de um modelo em agent_models.
const MaxModelLen = 128

// modelRe é o formato de um modelo em agent_models: apelido (sonnet, opus,
// haiku, fable, inherit) ou ID completo, com sufixo [1m] opcional. Sem espaço,
// "#", aspas nem chaves, e terminado em letra ou dígito ("x:" no fim da linha
// seria um mapeamento): o valor vai cru para o front matter YAML do subagente
// (TD-59).
var modelRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9._:/-]*[a-z0-9])?(\[1m\])?$`)

// ValidModel diz se m pode ir para o campo model: de um subagente (TD-59).
func ValidModel(m string) bool {
	return len(m) <= MaxModelLen && modelRe.MatchString(m)
}

// Config é o conteúdo de .pipeline-claude.json.
//
// Caminhos e padrões de caminho são relativos à raiz do projeto, com "/" como
// separador, sem ".." que saia da raiz e sem "/" inicial. Um padrão casa com o
// caminho exato ou com tudo abaixo dele como diretório; "/" final é opcional e
// só documenta a intenção. O casamento não diferencia caixa (TD-09).
type Config struct {
	// Version é a versão do formato. Obrigatória; só 1 é aceita (TD-14).
	Version int `json:"version"`

	// ProjectType é o tipo de projeto: "api" (TD-07) ou "monorepo" (TD-51).
	// Informativo para hook, validate, sensors e delivery; o adopt só aceita
	// "api".
	ProjectType string `json:"project_type"`

	// Database é o banco de dados do projeto: "postgres" (TD-07), "document"
	// ou "none" (TD-51). Informativo como ProjectType; o adopt só aceita
	// "postgres".
	Database string `json:"database"`

	// GitProvider é o provedor do repositório: "github" ou "gitlab" (TD-07).
	GitProvider string `json:"git_provider"`

	// BaseRef é a referência git contra a qual o validador calcula o diff da
	// delivery. Padrão: "origin/main".
	BaseRef string `json:"base_ref"`

	// DeliveriesDir é o diretório dos relatórios de entrega, um subdiretório
	// por delivery. Padrão: "docs-ai/deliveries".
	DeliveriesDir string `json:"deliveries_dir"`

	// IndexFile é o índice em que toda delivery precisa estar registrada.
	// Padrão: "<deliveries_dir>/INDEX.md".
	IndexFile string `json:"index_file"`

	// ReportTemplate é o modelo de report usado para criar deliveries. Opcional.
	ReportTemplate string `json:"report_template"`

	// DeliveryIDPattern é a expressão regular que todo delivery_id precisa
	// casar. Opcional; se informada, tem de ser ancorada ("^...$").
	DeliveryIDPattern string `json:"delivery_id_pattern"`

	// DeliveryPrefixes são os prefixos de delivery_id aceitos pelo projeto
	// (por exemplo "FEAT", "FIX"). Opcional.
	DeliveryPrefixes []string `json:"delivery_prefixes"`

	// InvariantsFiles são os documentos de invariantes que os agentes leem
	// antes de alterar o projeto. Opcional.
	InvariantsFiles []string `json:"invariants_files"`

	// ProtectedPaths são os padrões que só agentes editores podem alterar; a
	// sessão principal nunca altera (TD-10). Obrigatório e não vazio.
	ProtectedPaths []string `json:"protected_paths"`

	// NoAgentPaths são os padrões que nenhum agente altera, nem editor: a
	// mudança é feita fora da sessão (TD-10). Todo padrão daqui precisa estar
	// coberto por ProtectedPaths.
	NoAgentPaths []string `json:"no_agent_paths"`

	// EditorAgents são os subagentes (agent_type) autorizados a alterar
	// ProtectedPaths. Nomes no formato ^[a-z][a-z0-9-]*$.
	EditorAgents []string `json:"editor_agents"`

	// ReportWriters são os subagentes (agent_type) fora de EditorAgents que
	// escrevem a própria seção do report: o hook os limita a DeliveriesDir
	// (TD-35). Nomes no formato ^[a-z][a-z0-9-]*$; exige DeliveriesDir fora de
	// ProtectedPaths.
	ReportWriters []string `json:"report_writers"`

	// EnabledModules são os módulos opcionais ativos no projeto, do catálogo
	// Modules.
	EnabledModules []string `json:"enabled_modules"`

	// SecuritySurfacePaths são os padrões cuja alteração exige
	// require_security no report, mesmo que o triage não tenha marcado.
	SecuritySurfacePaths []string `json:"security_surface_paths"`

	// HookLog é o arquivo, relativo à raiz, em que o hook acrescenta uma linha
	// JSON por decisão (TD-45). Vazio desliga o log. O próprio arquivo nunca é
	// editado por ferramenta.
	HookLog string `json:"hook_log"`

	// SecuritySurfaceImports substitui DefaultSensitiveImports: o doctor avisa
	// quando um pacote fora de security_surface_paths importa um deles
	// (TD-44). Ausente vale a lista padrão; presente, não pode ser vazia.
	SecuritySurfaceImports []string `json:"security_surface_imports"`

	// AutoFlags liga flag do report a padrões de caminho: se o diff tocar um
	// padrão, a flag precisa estar true (TD-13). Chaves ^require_[a-z_]+$.
	AutoFlags map[string][]string `json:"auto_flags"`

	// ReportSchema é o esquema do report de delivery (TD-12). Ausente, vale
	// DefaultReportSchema; presente, substitui o padrão por inteiro.
	ReportSchema *ReportSchema `json:"report_schema"`

	// Sensors são as verificações do projeto, executadas por
	// `pipeline-claude sensors` e pela ferramenta MCP pipeline_sensors (TD-19).
	Sensors []Sensor `json:"sensors"`

	// HandoffContract faz a ferramenta MCP pipeline_handoff_put recusar
	// handoff fora do contrato: campo ausente, STATUS ou sinal com valor
	// inválido, DELIVERY_ID ou AGENT de outro (TD-55). Ausente é false.
	HandoffContract bool `json:"handoff_contract"`

	// AgentModels liga subagente gerenciado (CoreAgents ou módulo de
	// enabled_modules) ao modelo gravado no campo model: do front matter pelo
	// sync (TD-59). Ausente, nenhum subagente ganha model: e todos seguem a
	// ordem padrão do Claude Code.
	AgentModels map[string]string `json:"agent_models"`

	// root é a raiz do projeto, preenchida no carregamento.
	root string
}

// ReportSchema descreve o que um report de delivery precisa conter (TD-12).
type ReportSchema struct {
	// SectionLevel é o nível de título que abre seção (2 = "## "), de 1 a 6.
	SectionLevel int `json:"section_level"`

	// FrontRequired são as chaves obrigatórias e não vazias do front matter.
	FrontRequired []string `json:"front_required"`

	// SectionsRequired são as seções obrigatórias e não vazias.
	SectionsRequired []string `json:"sections_required"`

	// FieldsRequired lista, por seção, os campos ("- Nome: valor") que
	// precisam de valor fora de PlaceholderValues.
	FieldsRequired map[string][]string `json:"fields_required"`

	// FlagSections liga uma flag do front matter à seção e aos campos exigidos
	// quando ela é true. Chaves ^require_[a-z_]+$.
	FlagSections map[string]FlagSection `json:"flag_sections"`

	// FlagFront liga uma flag do front matter aos campos do front matter
	// exigidos quando ela é true (ex.: arquitetura_change → aprovação),
	// TD-30. Chaves e campos ^[a-z][a-z0-9_]*$; a flag tem valor estrito.
	FlagFront map[string][]string `json:"flag_front"`

	// ChecklistSection é a seção em que item "- [ ]" reprova o report.
	ChecklistSection string `json:"checklist_section"`

	// PlaceholderValues são valores tratados como não preenchidos, comparados
	// sem diferenciar caixa e sem espaços nas pontas.
	PlaceholderValues []string `json:"placeholder_values"`

	// ForbidMarkers são marcadores que reprovam o report quando aparecem como
	// palavra inteira fora de bloco de código.
	ForbidMarkers []string `json:"forbid_markers"`
}

// FlagSection é a seção e os campos exigidos por uma flag do report.
type FlagSection struct {
	// Section é o título da seção exigida.
	Section string `json:"section"`
	// Fields são os campos obrigatórios dessa seção.
	Fields []string `json:"fields"`
}

// Sensor é uma verificação executada sobre a delivery.
type Sensor struct {
	// Name identifica o sensor; único, no formato ^[a-z][a-z0-9_]*$.
	Name string `json:"name"`
	// Cmd é o comando e seus argumentos, executado sem shell. Não vazio.
	Cmd []string `json:"cmd"`
	// Format diz como ler a saída do comando. Vazio guarda a saída crua;
	// SensorFormatGoTestJSON lê eventos do go test -json e resume (TD-43).
	Format string `json:"format,omitempty"`
	// Skips diz o que fazer com testes pulados: SkipsWarn (padrão com Format)
	// avisa e mantém o sensor verde; SkipsFail reprova. Só vale com Format.
	Skips string `json:"skips,omitempty"`
	// Timeout é o prazo próprio do sensor, no formato de time.ParseDuration
	// ("90s", "40m"), maior que zero e até MaxSensorTimeout. Vazio deixa o
	// prazo com o chamador. Um prazo explícito na chamada vence (TD-47).
	Timeout string `json:"timeout,omitempty"`
	// OnDemand tira o sensor da execução sem nomes: ele só roda quando pedido
	// pelo nome (TD-47). Serve a sensores lentos que não cabem em toda rodada.
	OnDemand bool `json:"on_demand,omitempty"`
}

// MaxSensorTimeout é o maior Sensor.Timeout aceito (o mesmo teto do
// timeout_seconds da ferramenta MCP pipeline_sensors).
const MaxSensorTimeout = 24 * time.Hour

// TimeoutDuration devolve o Timeout lido, ou 0 quando ausente. A config
// carregada já foi validada; valor ilegível também devolve 0.
func (s Sensor) TimeoutDuration() time.Duration {
	if s.Timeout == "" {
		return 0
	}
	d, err := time.ParseDuration(s.Timeout)
	if err != nil || d <= 0 {
		return 0
	}
	return d
}

// Valores de Sensor.Format e Sensor.Skips (TD-43).
const (
	SensorFormatGoTestJSON = "go-test-json"
	SkipsWarn              = "warn"
	SkipsFail              = "fail"
)

// DefaultReportSchema devolve o esquema de report padrão. Cada chamada devolve
// uma cópia independente.
func DefaultReportSchema() ReportSchema {
	return ReportSchema{
		SectionLevel:     2,
		FrontRequired:    []string{"delivery_id", "status"},
		SectionsRequired: []string{"PM/Triage", "Architecture/Guardrails", "Dev", "QA", "Docs", "Final Checklist"},
		FieldsRequired: map[string][]string{
			"PM/Triage":               {"Escopo fechado", "Criterios de aceite", "Riscos"},
			"Architecture/Guardrails": {"Invariantes aplicaveis", "Arquivos provaveis de impacto"},
			"Dev":                     {"Arquivos alterados", "Resumo tecnico", "Testes criados/ajustados", "Evidencias (codigo/teste)"},
			"QA":                      {"Resultado", "Cenarios executados"},
			"Docs":                    {"Docs atualizados"},
		},
		FlagSections: map[string]FlagSection{
			"require_security":    {Section: "Security", Fields: []string{"Resultado"}},
			"require_release_ops": {Section: "Release/Ops", Fields: []string{"Plano de rollback"}},
		},
		ChecklistSection:  "Final Checklist",
		PlaceholderValues: []string{"", "todo", "tbd", "pendente", "n/a", "<delivery_id>", "<modulo>"},
		ForbidMarkers:     []string{"TODO", "TBD", "FIXME", "XXX"},
	}
}

// Root devolve o diretório raiz do projeto (onde o arquivo foi encontrado).
func (c *Config) Root() string { return c.root }

// Find sobe a partir de start procurando FileName, até a raiz do filesystem.
// Devolve o caminho do arquivo encontrado, ErrNotFound se não houver nenhum, ou
// erro se um candidato não puder ser verificado ou não for arquivo regular.
func Find(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", fmt.Errorf("config: caminho inicial inválido: %w", err)
	}
	for {
		candidate := filepath.Join(dir, FileName)
		info, err := os.Stat(candidate)
		switch {
		case err == nil && info.Mode().IsRegular():
			return candidate, nil
		case err == nil:
			return "", fmt.Errorf("config: %s não é um arquivo regular", candidate)
		case !errors.Is(err, fs.ErrNotExist):
			return "", fmt.Errorf("config: falha ao procurar %s: %w", candidate, err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ErrNotFound
		}
		dir = parent
	}
}

// Load procura e carrega a configuração a partir de start.
func Load(start string) (*Config, error) {
	file, err := Find(start)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("config: falha ao ler %s: %w", file, err)
	}
	c, err := decode(data)
	if err != nil {
		return nil, fmt.Errorf("config: %s: %w", file, err)
	}
	c.root = filepath.Dir(file)
	return c, nil
}

// Parse interpreta e valida data com as mesmas regras de Load, sem ler o
// disco: serve para conferir uma configuração antes de gravá-la (adopt). Na
// Config devolvida, Root() é vazio.
func Parse(data []byte) (*Config, error) {
	c, err := decode(data)
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return c, nil
}

// decode interpreta, completa com os padrões e valida o conteúdo do arquivo.
func decode(data []byte) (*Config, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var c Config
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("JSON inválido: conteúdo depois do objeto de configuração")
	}
	if err := c.normalize(); err != nil {
		return nil, err
	}
	return &c, nil
}

var (
	nameRe         = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	flagRe         = regexp.MustCompile(`^require_[a-z_]+$`)
	frontKeyRe     = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	sensorRe       = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	driveRe        = regexp.MustCompile(`^[A-Za-z]:`)
	errVersion     = errors.New("version é obrigatória e precisa ser 1")
	errNoProtected = errors.New("protected_paths está vazio: o hook não protegeria nada")
)

// normalize aplica os padrões, valida cada campo e deixa os caminhos na forma
// limpa. Erro descreve o campo e o motivo.
func (c *Config) normalize() error {
	if c.Version != 1 {
		if c.Version == 0 {
			return errVersion
		}
		return fmt.Errorf("version %d não suportada por este binário (esperado 1)", c.Version)
	}
	if err := oneOf("project_type", c.ProjectType, "api", "monorepo"); err != nil {
		return err
	}
	if err := oneOf("database", c.Database, "postgres", "document", "none"); err != nil {
		return err
	}
	if err := oneOf("git_provider", c.GitProvider, "github", "gitlab"); err != nil {
		return err
	}

	if c.BaseRef == "" {
		c.BaseRef = "origin/main"
	}
	if strings.HasPrefix(c.BaseRef, "-") || strings.ContainsFunc(c.BaseRef, isSpaceOrControl) {
		return fmt.Errorf("base_ref %q inválido: não pode começar com \"-\" nem ter espaço", c.BaseRef)
	}

	if c.DeliveriesDir == "" {
		c.DeliveriesDir = "docs-ai/deliveries"
	}
	dd, err := cleanRel(c.DeliveriesDir)
	if err != nil {
		return fmt.Errorf("deliveries_dir: %w", err)
	}
	c.DeliveriesDir = strings.TrimSuffix(dd, "/")
	if c.IndexFile == "" {
		c.IndexFile = path.Join(c.DeliveriesDir, "INDEX.md")
	}
	if c.IndexFile, err = cleanFile(c.IndexFile); err != nil {
		return fmt.Errorf("index_file: %w", err)
	}
	if c.ReportTemplate != "" {
		if c.ReportTemplate, err = cleanFile(c.ReportTemplate); err != nil {
			return fmt.Errorf("report_template: %w", err)
		}
	}
	if c.HookLog != "" {
		if c.HookLog, err = cleanFile(c.HookLog); err != nil {
			return fmt.Errorf("hook_log: %w", err)
		}
	}
	for i, f := range c.InvariantsFiles {
		if c.InvariantsFiles[i], err = cleanFile(f); err != nil {
			return fmt.Errorf("invariants_files[%d]: %w", i, err)
		}
	}

	if c.DeliveryIDPattern != "" {
		if err := checkAnchored(c.DeliveryIDPattern); err != nil {
			return fmt.Errorf("delivery_id_pattern %q: %w", c.DeliveryIDPattern, err)
		}
	}
	for i, p := range c.DeliveryPrefixes {
		if p == "" || p != strings.TrimSpace(p) {
			return fmt.Errorf("delivery_prefixes[%d] %q: vazio ou com espaço nas pontas", i, p)
		}
	}

	if len(c.ProtectedPaths) == 0 {
		return errNoProtected
	}
	if err := cleanAll("protected_paths", c.ProtectedPaths); err != nil {
		return err
	}
	if err := cleanAll("no_agent_paths", c.NoAgentPaths); err != nil {
		return err
	}
	for i, n := range c.NoAgentPaths {
		if !matchesAny(strings.TrimSuffix(n, "/"), c.ProtectedPaths) {
			return fmt.Errorf("no_agent_paths[%d] %q não está coberto por protected_paths", i, n)
		}
	}
	if err := cleanAll("security_surface_paths", c.SecuritySurfacePaths); err != nil {
		return err
	}
	if c.SecuritySurfaceImports != nil && len(c.SecuritySurfaceImports) == 0 {
		return errors.New("security_surface_imports vazio: remova o campo para usar a lista padrão")
	}
	for i, imp := range c.SecuritySurfaceImports {
		if imp == "" || strings.ContainsFunc(imp, unicode.IsSpace) || strings.HasPrefix(imp, "/") ||
			strings.HasSuffix(imp, "/") || strings.Contains(imp, "//") || strings.Contains(imp, `\`) {
			return fmt.Errorf("security_surface_imports[%d] %q inválido: use um caminho de import, como \"database/sql\"", i, imp)
		}
	}
	for flag, patterns := range c.AutoFlags {
		if !flagRe.MatchString(flag) {
			return fmt.Errorf("auto_flags: chave %q inválida (formato ^require_[a-z_]+$)", flag)
		}
		if len(patterns) == 0 {
			return fmt.Errorf("auto_flags[%q]: lista de padrões vazia", flag)
		}
		if err := cleanAll(fmt.Sprintf("auto_flags[%q]", flag), patterns); err != nil {
			return err
		}
	}

	for i, a := range c.EditorAgents {
		if !nameRe.MatchString(a) {
			return fmt.Errorf("editor_agents[%d] %q inválido (formato ^[a-z][a-z0-9-]*$)", i, a)
		}
	}
	seenWriter := map[string]bool{}
	for i, a := range c.ReportWriters {
		switch {
		case !nameRe.MatchString(a):
			return fmt.Errorf("report_writers[%d] %q inválido (formato ^[a-z][a-z0-9-]*$)", i, a)
		case seenWriter[a]:
			return fmt.Errorf("report_writers[%d] %q repetido", i, a)
		case c.IsEditorAgent(a):
			return fmt.Errorf("report_writers[%d] %q está em editor_agents: editor já escreve em todo caminho (TD-35)", i, a)
		}
		seenWriter[a] = true
	}
	if len(c.ReportWriters) > 0 && c.IsProtected(path.Join(c.DeliveriesDir, "report.md")) {
		return fmt.Errorf("report_writers exige deliveries_dir %q fora de protected_paths: senão o hook bloqueia a escrita do report (TD-35)", c.DeliveriesDir)
	}
	seenModule := map[string]bool{}
	for i, m := range c.EnabledModules {
		if !nameRe.MatchString(m) {
			return fmt.Errorf("enabled_modules[%d] %q inválido (formato ^[a-z][a-z0-9-]*$)", i, m)
		}
		if !Modules[m] {
			return fmt.Errorf("enabled_modules[%d] %q não está no catálogo de módulos", i, m)
		}
		if seenModule[m] {
			return fmt.Errorf("enabled_modules[%d] %q repetido; deixe uma ocorrência só (TD-28)", i, m)
		}
		seenModule[m] = true
	}

	if err := c.validateAgentModels(); err != nil {
		return err
	}

	if c.ReportSchema == nil {
		s := DefaultReportSchema()
		c.ReportSchema = &s
	}
	if err := c.ReportSchema.validate(); err != nil {
		return fmt.Errorf("report_schema: %w", err)
	}

	seen := make(map[string]bool, len(c.Sensors))
	for i, s := range c.Sensors {
		if !sensorRe.MatchString(s.Name) {
			return fmt.Errorf("sensors[%d]: name %q inválido (formato ^[a-z][a-z0-9_]*$)", i, s.Name)
		}
		if seen[s.Name] {
			return fmt.Errorf("sensors[%d]: name %q repetido", i, s.Name)
		}
		seen[s.Name] = true
		if len(s.Cmd) == 0 || s.Cmd[0] == "" {
			return fmt.Errorf("sensors[%d] %q: cmd vazio", i, s.Name)
		}
		switch s.Format {
		case "", SensorFormatGoTestJSON:
		default:
			return fmt.Errorf("sensors[%d] %q: format %q desconhecido (use %q)", i, s.Name, s.Format, SensorFormatGoTestJSON)
		}
		switch {
		case s.Skips != "" && s.Format == "":
			return fmt.Errorf("sensors[%d] %q: skips só vale com format", i, s.Name)
		case s.Skips == "" && s.Format != "":
			c.Sensors[i].Skips = SkipsWarn
		case s.Skips != "" && s.Skips != SkipsWarn && s.Skips != SkipsFail:
			return fmt.Errorf("sensors[%d] %q: skips %q desconhecido (use %q ou %q)", i, s.Name, s.Skips, SkipsWarn, SkipsFail)
		}
		if s.Timeout != "" {
			d, err := time.ParseDuration(s.Timeout)
			if err != nil || d <= 0 || d > MaxSensorTimeout {
				return fmt.Errorf("sensors[%d] %q: timeout %q inválido (duração positiva até %s, ex.: \"90s\", \"40m\")", i, s.Name, s.Timeout, MaxSensorTimeout)
			}
		}
	}
	return nil
}

// validateAgentModels confere agent_models (TD-59): chave é subagente que o
// toolkit gerencia neste projeto; valor é modelo que cabe numa linha de YAML.
// Erros em ordem de chave, para a mensagem ser determinística.
func (c *Config) validateAgentModels() error {
	agents := make([]string, 0, len(c.AgentModels))
	for a := range c.AgentModels {
		agents = append(agents, a)
	}
	sort.Strings(agents)
	for _, a := range agents {
		switch {
		case !nameRe.MatchString(a):
			return fmt.Errorf("agent_models: subagente %q inválido (formato ^[a-z][a-z0-9-]*$)", a)
		case Modules[a] && !c.IsModuleEnabled(a):
			return fmt.Errorf("agent_models: subagente %q é do módulo que não está em enabled_modules; ligue o módulo ou tire a entrada", a)
		case !Modules[a] && !slices.Contains(CoreAgents, a):
			return fmt.Errorf("agent_models: subagente %q não é gerenciado pelo toolkit; o model: de subagente próprio fica no arquivo dele", a)
		}
		if m := c.AgentModels[a]; !ValidModel(m) {
			return fmt.Errorf("agent_models[%q]: modelo %q inválido: use sonnet, opus, haiku, fable, inherit ou um ID completo, como \"claude-opus-5-5\" (até %d caracteres, sem espaço)", a, m, MaxModelLen)
		}
	}
	return nil
}

// validate aplica as mesmas regras que report.Check aplica ao esquema
// (report.validateSchema), para que uma config aceita aqui nunca falhe lá.
// Mudou uma, mude a outra.
func (s *ReportSchema) validate() error {
	if s.SectionLevel < 1 || s.SectionLevel > 6 {
		return fmt.Errorf("section_level %d fora do intervalo 1 a 6", s.SectionLevel)
	}
	for i, k := range s.FrontRequired {
		if strings.TrimSpace(k) == "" {
			return fmt.Errorf("front_required[%d] vazio", i)
		}
	}
	for i, t := range s.SectionsRequired {
		if blankTitle(t) {
			return fmt.Errorf("sections_required[%d] %q vazio", i, t)
		}
	}
	for sec, fields := range s.FieldsRequired {
		if blankTitle(sec) {
			return fmt.Errorf("fields_required: seção %q vazia", sec)
		}
		for i, f := range fields {
			if blankTitle(f) {
				return fmt.Errorf("fields_required[%q][%d] %q vazio", sec, i, f)
			}
		}
	}
	for flag, fs := range s.FlagSections {
		if !flagRe.MatchString(flag) {
			return fmt.Errorf("flag_sections: chave %q inválida (formato ^require_[a-z_]+$)", flag)
		}
		if blankTitle(fs.Section) {
			return fmt.Errorf("flag_sections[%q]: section %q vazia", flag, fs.Section)
		}
		for i, f := range fs.Fields {
			if blankTitle(f) {
				return fmt.Errorf("flag_sections[%q].fields[%d] %q vazio", flag, i, f)
			}
		}
	}
	for flag, keys := range s.FlagFront {
		if !frontKeyRe.MatchString(flag) {
			return fmt.Errorf("flag_front: chave %q inválida (formato ^[a-z][a-z0-9_]*$)", flag)
		}
		if len(keys) == 0 {
			return fmt.Errorf("flag_front[%q] sem campos", flag)
		}
		for i, k := range keys {
			if !frontKeyRe.MatchString(k) {
				return fmt.Errorf("flag_front[%q][%d] %q inválido (formato ^[a-z][a-z0-9_]*$)", flag, i, k)
			}
		}
	}
	if strings.TrimSpace(s.ChecklistSection) != "" && blankTitle(s.ChecklistSection) {
		return fmt.Errorf("checklist_section %q inválida", s.ChecklistSection)
	}
	for i, m := range s.ForbidMarkers {
		if m == "" || strings.TrimSpace(m) != m {
			return fmt.Errorf("forbid_markers[%d] %q vazio ou com espaço nas pontas", i, m)
		}
	}
	return nil
}

// blankTitle diz se um título ou nome de campo fica vazio na normalização do
// report (report.NormalizeTitle), que descarta espaços, ":", "." e marcas de
// acento combinantes. Acentos pré-compostos viram letra e nunca somem.
func blankTitle(s string) bool {
	for _, r := range s {
		if r != ':' && r != '.' && !unicode.IsSpace(r) && !unicode.Is(unicode.Mn, r) {
			return false
		}
	}
	return true
}

func oneOf(field, value string, allowed ...string) error {
	if slices.Contains(allowed, value) {
		return nil
	}
	want := `"` + strings.Join(allowed, `" ou "`) + `"`
	if value == "" {
		return fmt.Errorf("%s é obrigatório (%s)", field, want)
	}
	return fmt.Errorf("%s %q não suportado (use %s)", field, value, want)
}

func isSpaceOrControl(r rune) bool {
	return r <= ' ' || r == 0x7f
}

// cleanRel valida um caminho relativo à raiz e devolve a forma limpa, mantendo
// a "/" final se houver.
func cleanRel(p string) (string, error) {
	switch {
	case p == "":
		return "", errors.New("caminho vazio")
	case p != strings.TrimSpace(p):
		return "", fmt.Errorf("%q tem espaço nas pontas", p)
	case strings.Contains(p, `\`):
		return "", fmt.Errorf(`%q usa "\"; use "/" como separador`, p)
	case strings.HasPrefix(p, "/"), driveRe.MatchString(p):
		return "", fmt.Errorf("%q é absoluto; use caminho relativo à raiz do projeto", p)
	}
	clean := path.Clean(p)
	switch {
	case clean == ".":
		return "", fmt.Errorf("%q aponta para a raiz do projeto inteira", p)
	case clean == ".." || strings.HasPrefix(clean, "../"):
		return "", fmt.Errorf("%q sai da raiz do projeto", p)
	}
	if strings.HasSuffix(p, "/") {
		clean += "/"
	}
	return clean, nil
}

// cleanFile é cleanRel para caminho que precisa ser arquivo.
func cleanFile(p string) (string, error) {
	clean, err := cleanRel(p)
	if err != nil {
		return "", err
	}
	if strings.HasSuffix(clean, "/") {
		return "", fmt.Errorf("%q termina em \"/\"; esperado um arquivo", p)
	}
	return clean, nil
}

// cleanAll aplica cleanRel a cada item de list, no lugar.
func cleanAll(field string, list []string) error {
	for i, p := range list {
		clean, err := cleanRel(p)
		if err != nil {
			return fmt.Errorf("%s[%d]: %w", field, i, err)
		}
		list[i] = clean
	}
	return nil
}

// checkAnchored exige que expr compile e só case o texto inteiro: a árvore,
// sem capturas externas, precisa ser ^ seguido de algo seguido de $. Isso
// rejeita "^a|b$" e "(?m)^a$", que passariam numa checagem de prefixo/sufixo.
func checkAnchored(expr string) error {
	if _, err := regexp.Compile(expr); err != nil {
		return fmt.Errorf("não compila: %w", err)
	}
	re, err := syntax.Parse(expr, syntax.Perl)
	if err != nil {
		return fmt.Errorf("não compila: %w", err)
	}
	re = re.Simplify()
	for re.Op == syntax.OpCapture && len(re.Sub) == 1 {
		re = re.Sub[0]
	}
	if re.Op == syntax.OpConcat && len(re.Sub) >= 2 &&
		re.Sub[0].Op == syntax.OpBeginText && re.Sub[len(re.Sub)-1].Op == syntax.OpEndText {
		return nil
	}
	return errors.New(`precisa ser ancorada no texto inteiro ("^...$")`)
}

// IsModuleEnabled informa se o módulo opcional name está habilitado no projeto.
func (c *Config) IsModuleEnabled(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	for _, m := range c.EnabledModules {
		if strings.EqualFold(m, name) {
			return true
		}
	}
	return false
}

// IsEditorAgent informa se agentType pode editar caminho protegido.
// Um agentType vazio significa sessão principal, que nunca pode (TD-10).
func (c *Config) IsEditorAgent(agentType string) bool {
	agentType = strings.TrimSpace(agentType)
	if agentType == "" {
		return false
	}
	for _, a := range c.EditorAgents {
		if strings.EqualFold(a, agentType) {
			return true
		}
	}
	return false
}

// IsReportWriter informa se agentType está em report_writers (TD-35). Um
// agentType vazio (sessão principal) nunca está.
func (c *Config) IsReportWriter(agentType string) bool {
	agentType = strings.TrimSpace(agentType)
	if agentType == "" {
		return false
	}
	for _, a := range c.ReportWriters {
		if strings.EqualFold(a, agentType) {
			return true
		}
	}
	return false
}

// InDeliveries informa se rel, relativo à raiz do projeto, é um caminho dentro
// de deliveries_dir (o próprio diretório não conta).
// Compara sem diferenciar caixa, como matchesAny (TD-09).
func (c *Config) InDeliveries(rel string) bool {
	dir := strings.ToLower(c.DeliveriesDir)
	rel = strings.ToLower(path.Clean(filepath.ToSlash(rel)))
	return dir != "" && strings.HasPrefix(rel, dir+"/")
}

// IsProtected informa se rel, relativo à raiz do projeto, cai em protected_paths.
// A resolução de caminho absoluto e symlinks é do chamador (TD-09).
func (c *Config) IsProtected(rel string) bool {
	return matchesAny(rel, c.ProtectedPaths)
}

// IsNoAgent informa se rel, relativo à raiz do projeto, cai em no_agent_paths.
func (c *Config) IsNoAgent(rel string) bool {
	return matchesAny(rel, c.NoAgentPaths)
}

// IsHookLog informa se rel, relativo à raiz do projeto, é o arquivo de
// hook_log, pela mesma regra de casamento dos caminhos protegidos. Sem
// hook_log, nada é.
func (c *Config) IsHookLog(rel string) bool {
	if c.HookLog == "" {
		return false
	}
	return matchesAny(rel, []string{c.HookLog})
}

// IsSecuritySurface informa se rel, relativo à raiz do projeto, toca a
// superfície de segurança.
func (c *Config) IsSecuritySurface(rel string) bool {
	return matchesAny(rel, c.SecuritySurfacePaths)
}

// DefaultSensitiveImports são os imports sensíveis quando a config não traz
// security_surface_imports (TD-44).
var DefaultSensitiveImports = []string{"database/sql", "os/exec", "github.com/jackc/pgx", "github.com/lib/pq"}

// SensitiveImports devolve a lista de imports sensíveis em vigor: a da config
// ou, sem ela, uma cópia de DefaultSensitiveImports.
func (c *Config) SensitiveImports() []string {
	if c.SecuritySurfaceImports != nil {
		return c.SecuritySurfaceImports
	}
	return slices.Clone(DefaultSensitiveImports)
}

// SensitiveImport devolve o item de SensitiveImports que casa com o caminho de
// import imp (igual a ele ou prefixo seguido de "/"), ou "" se nenhum casar.
func (c *Config) SensitiveImport(imp string) string {
	for _, s := range c.SensitiveImports() {
		if imp == s || strings.HasPrefix(imp, s+"/") {
			return s
		}
	}
	return ""
}

// FlagsTriggeredBy devolve, em ordem alfabética, as flags de auto_flags cujos
// padrões casam com rel (TD-13). Nil se nenhuma casar.
func (c *Config) FlagsTriggeredBy(rel string) []string {
	var flags []string
	for flag, patterns := range c.AutoFlags {
		if matchesAny(rel, patterns) {
			flags = append(flags, flag)
		}
	}
	sort.Strings(flags)
	return flags
}

// matchesAny aplica as regras de casamento de padrão a rel: o padrão, sem a
// "/" final, casa com o caminho exato ou com tudo abaixo dele. A comparação não
// diferencia caixa, errando para o lado do bloqueio em filesystem
// case-insensitive (TD-09). rel fora da raiz ("../...") nunca casa.
func matchesAny(rel string, patterns []string) bool {
	if rel == "" {
		return false
	}
	rel = strings.ToLower(path.Clean(filepath.ToSlash(rel)))
	if rel == "." || rel == ".." || strings.HasPrefix(rel, "../") || strings.HasPrefix(rel, "/") {
		return false
	}
	for _, p := range patterns {
		p = strings.ToLower(strings.TrimSuffix(p, "/"))
		if p == "" {
			continue
		}
		if rel == p || strings.HasPrefix(rel, p+"/") {
			return true
		}
	}
	return false
}
