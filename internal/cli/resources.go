package cli

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hitechcloudvn/hitechcloud-cli/internal/api"
	"github.com/hitechcloudvn/hitechcloud-cli/internal/output"
)

// pageFlags adds --page/--per-page (and optionally --status) to a list command.
type pageFlags struct {
	page, perPage int
	status        string
}

func (p *pageFlags) bind(cmd *cobra.Command, withStatus bool) {
	cmd.Flags().IntVar(&p.page, "page", 0, "page number")
	cmd.Flags().IntVar(&p.perPage, "per-page", 0, "items per page")
	if withStatus {
		cmd.Flags().StringVar(&p.status, "status", "", "filter by status")
	}
}

func (p *pageFlags) query() url.Values {
	q := url.Values{}
	if p.page > 0 {
		q.Set("page", strconv.Itoa(p.page))
	}
	if p.perPage > 0 {
		q.Set("per_page", strconv.Itoa(p.perPage))
	}
	if p.status != "" {
		q.Set("status", p.status)
	}
	return q
}

// listCommand builds a `list` subcommand for a collection endpoint.
func (a *App) listCommand(short, path, key string, withStatus bool, cols []output.Column) *cobra.Command {
	var pf pageFlags
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   short,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := a.client()
			if err != nil {
				return err
			}
			v, err := c.Get(ctxFor(cmd), path, pf.query())
			if err != nil {
				return err
			}
			return a.printer().List(output.ExtractList(v, key), cols, v)
		},
	}
	pf.bind(cmd, withStatus)
	return cmd
}

// getCommand builds a `get <id>` subcommand; pathFor maps the argument to a path.
func (a *App) getCommand(use, short string, pathFor func(string) string) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := a.client()
			if err != nil {
				return err
			}
			v, err := c.Get(ctxFor(cmd), pathFor(args[0]), nil)
			if err != nil {
				return err
			}
			return a.printer().Auto(v)
		},
	}
}

func seg(s string) string { return url.PathEscape(s) }

func (a *App) servicesCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "services", Aliases: []string{"service", "svc"}, Short: "View your services"}
	cmd.AddCommand(
		a.listCommand("List services", "/service", "services", true, []output.Column{
			output.Col("id", "id"), output.Col("domain", "domain", "label"), output.Col("product", "name", "product"),
			output.Col("status", "status"), output.Col("next due", "next_due", "nextdue", "expires"),
			output.Col("total", "total", "recurring_amount"), output.Col("cycle", "billingcycle", "billing_cycle"),
		}),
		a.getCommand("get <id>", "Show a service", func(id string) string { return "/service/" + seg(id) }),
	)
	return cmd
}

func domainPath(arg string) string {
	if _, err := strconv.Atoi(arg); err == nil {
		return "/domain/" + seg(arg)
	}
	return "/domain/name/" + seg(arg)
}

// resolveDomainID accepts a numeric ID or a domain name.
func (a *App) resolveDomainID(cmd *cobra.Command, c *api.Client, arg string) (string, error) {
	if _, err := strconv.Atoi(arg); err == nil {
		return arg, nil
	}
	v, err := c.Get(ctxFor(cmd), "/domain/name/"+seg(arg), nil)
	if err != nil {
		return "", err
	}
	if id := findID(v); id != "" {
		return id, nil
	}
	return "", fmt.Errorf("could not find the ID of domain %q; pass the numeric ID instead", arg)
}

func findID(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	for _, k := range []string{"details", "domain"} {
		if inner, ok := m[k].(map[string]any); ok {
			if id := output.Cell(inner["id"]); id != "" {
				return id
			}
		}
	}
	return output.Cell(m["id"])
}

func (a *App) domainsCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "domains", Aliases: []string{"domain"}, Short: "View domains, check availability and manage nameservers"}
	cmd.AddCommand(
		a.listCommand("List domains", "/domain", "domains", false, []output.Column{
			output.Col("id", "id"), output.Col("domain", "name", "domain"), output.Col("status", "status"),
			output.Col("expires", "expires", "expirydate", "expiry_date", "next_due"),
			output.Col("auto renew", "autorenew", "auto_renew"),
		}),
		a.getCommand("get <id|name>", "Show a domain by ID or name", domainPath),
		a.domainCheckCommand(),
		a.nsCommand(),
	)
	return cmd
}

func (a *App) domainCheckCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "check <name>",
		Short:   "Check whether a domain name is available, with prices per period",
		Example: "  hitechcloud domains check example.vn",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := a.client()
			if err != nil {
				return err
			}
			name := strings.ToLower(strings.TrimSpace(args[0]))
			// POST /domain/lookup is a read-only lookup despite the method.
			v, err := c.Call(ctxFor(cmd), api.Request{
				Method: http.MethodPost, Path: "/domain/lookup",
				Query: url.Values{"name": {name}}, Body: map[string]string{"name": name},
			})
			if err != nil {
				return err
			}
			m, _ := v.(map[string]any)
			if a.format != output.Table || m == nil {
				return a.printer().Auto(v)
			}
			avail := "no"
			if b, _ := m["available"].(bool); b {
				avail = "yes"
			}
			if a.quiet {
				fmt.Fprintln(a.Out, avail)
				return nil
			}
			fmt.Fprintf(a.Out, "%s available: %s\n", output.Cell(m["name"]), avail)
			rows := output.ExtractList(m, "periods")
			if len(rows) == 0 {
				return nil
			}
			fmt.Fprintln(a.Out)
			return a.printer().List(rows, []output.Column{
				output.Col("years", "period"), output.Col("register", "register"),
				output.Col("renew", "renew"), output.Col("transfer", "transfer"),
			}, v)
		},
	}
}

func (a *App) nsCommand() *cobra.Command {
	ns := &cobra.Command{Use: "ns", Short: "Show or change the nameservers of a domain"}
	ns.AddCommand(&cobra.Command{
		Use:   "get <id|name>",
		Short: "Show nameservers",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := a.client()
			if err != nil {
				return err
			}
			id, err := a.resolveDomainID(cmd, c, args[0])
			if err != nil {
				return err
			}
			v, err := c.Get(ctxFor(cmd), "/domain/"+seg(id)+"/ns", nil)
			if err != nil {
				return err
			}
			return a.printer().Auto(v)
		},
	})
	var yes bool
	set := &cobra.Command{
		Use:     "set <id|name> <ns1> <ns2> [ns3] [ns4]",
		Short:   "Change nameservers (requires --yes or confirmation)",
		Example: "  hitechcloud domains ns set example.vn ns1.example.net ns2.example.net --yes",
		Args:    cobra.RangeArgs(3, 5),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := a.client()
			if err != nil {
				return err
			}
			id, err := a.resolveDomainID(cmd, c, args[0])
			if err != nil {
				return err
			}
			body := map[string]string{}
			for i, n := range args[1:] {
				body["ns"+strconv.Itoa(i+1)] = strings.TrimSpace(n)
			}
			if err := a.confirm(yes, fmt.Sprintf("Change nameservers of %s to %s?", args[0], strings.Join(args[1:], ", "))); err != nil {
				return err
			}
			return a.write(cmd, c, http.MethodPut, "/domain/"+seg(id)+"/ns", body)
		},
	}
	set.Flags().BoolVarP(&yes, "yes", "y", false, "confirm the change without prompting")
	ns.AddCommand(set)
	return ns
}

// write performs a mutating request and prints the response.
func (a *App) write(cmd *cobra.Command, c *api.Client, method, path string, body any) error {
	v, err := c.Call(ctxFor(cmd), api.Request{Method: method, Path: path, Body: body})
	if err != nil {
		return err
	}
	if a.quiet {
		return nil
	}
	if v == nil {
		a.infof("Done.\n")
		return nil
	}
	return a.printer().Auto(v)
}

func (a *App) dnsCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "dns", Short: "Manage DNS zones and records of DNS hosting services"}
	zoneCols := []output.Column{
		output.Col("service id", "service_id", "id"), output.Col("zone id", "domain_id", "zone_id"),
		output.Col("domain", "domain", "name"), output.Col("status", "status"),
	}
	zones := a.listCommand("List DNS zones (also: dns zones list)", "/dns", "zones", false, zoneCols)
	zones.Use, zones.Aliases = "zones", []string{"zone"}
	zones.AddCommand(a.listCommand("List DNS zones", "/dns", "zones", false, zoneCols))
	cmd.AddCommand(zones)

	records := &cobra.Command{Use: "records", Short: "DNS records of a zone (service ID + zone ID from `dns zones list`)"}
	records.AddCommand(&cobra.Command{
		Use:     "list <service-id> <zone-id>",
		Aliases: []string{"ls"},
		Short:   "List records in a zone",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := a.client()
			if err != nil {
				return err
			}
			v, err := c.Get(ctxFor(cmd), "/service/"+seg(args[0])+"/dns/"+seg(args[1]), nil)
			if err != nil {
				return err
			}
			rows := output.ExtractList(v, "records")
			if rows == nil {
				if m, ok := v.(map[string]any); ok {
					rows = output.ExtractList(m["zone"], "records")
				}
			}
			if rows == nil {
				return a.printer().Auto(v)
			}
			return a.printer().List(rows, []output.Column{
				output.Col("id", "id"), output.Col("name", "name"), output.Col("type", "type"),
				output.Col("content", "content"), output.Col("ttl", "ttl"), output.Col("priority", "priority", "prio"),
			}, v)
		},
	})

	var rec struct {
		name, typ, content string
		ttl, priority      int
		yes                bool
	}
	add := &cobra.Command{
		Use:     "add <service-id> <zone-id>",
		Short:   "Add a record (requires --yes or confirmation)",
		Example: "  hitechcloud dns records add 123 456 --name www --type A --content 203.0.113.10 --ttl 3600 --yes",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if rec.name == "" || rec.typ == "" || rec.content == "" {
				return &UsageError{Err: errors.New("--name, --type and --content are required")}
			}
			c, err := a.client()
			if err != nil {
				return err
			}
			body := map[string]any{"name": rec.name, "type": strings.ToUpper(rec.typ), "content": rec.content}
			if rec.ttl > 0 {
				body["ttl"] = rec.ttl
			}
			if cmd.Flags().Changed("priority") {
				body["priority"] = rec.priority
			}
			if err := a.confirm(rec.yes, fmt.Sprintf("Add %s record %s -> %s?", body["type"], rec.name, rec.content)); err != nil {
				return err
			}
			return a.write(cmd, c, http.MethodPost, "/service/"+seg(args[0])+"/dns/"+seg(args[1])+"/records", body)
		},
	}
	add.Flags().StringVar(&rec.name, "name", "", "record name (e.g. www or @)")
	add.Flags().StringVar(&rec.typ, "type", "", "record type (A, AAAA, CNAME, MX, TXT, ...)")
	add.Flags().StringVar(&rec.content, "content", "", "record value")
	add.Flags().IntVar(&rec.ttl, "ttl", 0, "TTL in seconds")
	add.Flags().IntVar(&rec.priority, "priority", 0, "priority (MX, SRV)")
	add.Flags().BoolVarP(&rec.yes, "yes", "y", false, "confirm without prompting")

	var delYes bool
	del := &cobra.Command{
		Use:     "delete <service-id> <zone-id> <record-id>",
		Aliases: []string{"rm"},
		Short:   "Delete a record (requires --yes or confirmation)",
		Args:    cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := a.client()
			if err != nil {
				return err
			}
			if err := a.confirm(delYes, fmt.Sprintf("Delete record %s from zone %s?", args[2], args[1])); err != nil {
				return err
			}
			return a.write(cmd, c, http.MethodDelete, "/service/"+seg(args[0])+"/dns/"+seg(args[1])+"/records/"+seg(args[2]), nil)
		},
	}
	del.Flags().BoolVarP(&delYes, "yes", "y", false, "confirm without prompting")
	records.AddCommand(add, del)
	cmd.AddCommand(records)
	return cmd
}

func (a *App) invoicesCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "invoices", Aliases: []string{"invoice"}, Short: "View invoices"}
	cmd.AddCommand(
		a.listCommand("List invoices", "/invoice", "invoices", true, []output.Column{
			output.Col("id", "id"), output.Col("number", "number", "invoice_number"),
			output.Col("status", "status"), output.Col("date", "date"),
			output.Col("due", "duedate", "due_date"), output.Col("total", "total"),
			output.Col("currency", "currency", "currency_code"),
		}),
		a.getCommand("get <id>", "Show an invoice", func(id string) string { return "/invoice/" + seg(id) }),
	)
	return cmd
}

func (a *App) ticketsCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "tickets", Aliases: []string{"ticket"}, Short: "View and create support tickets"}
	departments := a.listCommand("List support departments", "/ticket/departments", "departments", false, nil)
	departments.Use, departments.Aliases = "departments", nil
	cmd.AddCommand(
		a.listCommand("List tickets", "/tickets", "tickets", false, []output.Column{
			output.Col("number", "tid", "ticket_number", "number", "id"), output.Col("subject", "subject"),
			output.Col("status", "status"), output.Col("department", "deptname", "department"),
			output.Col("updated", "lastreply", "last_reply", "date"),
		}),
		a.getCommand("get <number>", "Show a ticket and its replies", func(n string) string { return "/tickets/" + seg(n) }),
		departments,
	)

	var t struct {
		subject, message, priority string
		department, service        int
	}
	create := &cobra.Command{
		Use:     "create",
		Short:   "Open a support ticket",
		Example: "  hitechcloud tickets create --department 1 --subject \"VPS unreachable\" --message \"Details...\"\n  hitechcloud tickets create --department 1 --subject Help --message - < body.txt",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			msg, err := a.messageArg(t.message)
			if err != nil {
				return err
			}
			if t.subject == "" || t.department == 0 {
				return &UsageError{Err: errors.New("--subject and --department are required (see `hitechcloud tickets departments`)")}
			}
			c, err := a.client()
			if err != nil {
				return err
			}
			body := map[string]any{"subject": t.subject, "message": msg, "department_id": t.department}
			if t.priority != "" {
				body["priority"] = t.priority
			}
			if t.service > 0 {
				body["service_id"] = t.service
			}
			return a.write(cmd, c, http.MethodPost, "/tickets", body)
		},
	}
	create.Flags().StringVar(&t.subject, "subject", "", "ticket subject")
	create.Flags().StringVar(&t.message, "message", "", "message text, or - to read from stdin")
	create.Flags().IntVar(&t.department, "department", 0, "department ID")
	create.Flags().StringVar(&t.priority, "priority", "", "priority (low, medium, high)")
	create.Flags().IntVar(&t.service, "service", 0, "related service ID")

	var replyMsg string
	reply := &cobra.Command{
		Use:   "reply <number>",
		Short: "Reply to a ticket",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			msg, err := a.messageArg(replyMsg)
			if err != nil {
				return err
			}
			c, err := a.client()
			if err != nil {
				return err
			}
			return a.write(cmd, c, http.MethodPost, "/tickets/"+seg(args[0]), map[string]any{"message": msg})
		},
	}
	reply.Flags().StringVar(&replyMsg, "message", "", "message text, or - to read from stdin")
	cmd.AddCommand(create, reply)
	return cmd
}

func (a *App) messageArg(v string) (string, error) {
	if v == "-" {
		b, err := io.ReadAll(io.LimitReader(a.In, 1<<20))
		if err != nil {
			return "", err
		}
		v = string(b)
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return "", &UsageError{Err: errors.New("--message is required (use - to read from stdin)")}
	}
	return v, nil
}

func (a *App) balanceCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "balance",
		Short: "Show account balance and credit",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := a.client()
			if err != nil {
				return err
			}
			v, err := c.Get(ctxFor(cmd), "/balance", nil)
			if err != nil {
				return err
			}
			if m, ok := v.(map[string]any); ok && a.format == output.Table {
				if d, ok := m["details"].(map[string]any); ok {
					return a.printer().Object(d, v)
				}
			}
			return a.printer().Auto(v)
		},
	}
}
