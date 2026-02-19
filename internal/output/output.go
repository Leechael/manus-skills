package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/itchyny/gojq"
	"github.com/leechael/manus-cli/internal/model"
)

// Formatter controls output rendering based on --json, --plain, --jq flags.
type Formatter struct {
	jsonOut bool
	plain   bool
	jqQuery *gojq.Query
}

// New creates a Formatter. If jqExpr is non-empty, it is compiled here.
func New(jsonOut, plain bool, jqExpr string) (*Formatter, error) {
	f := &Formatter{jsonOut: jsonOut, plain: plain}
	if jqExpr != "" {
		q, err := gojq.Parse(jqExpr)
		if err != nil {
			return nil, fmt.Errorf("invalid jq expression: %w", err)
		}
		f.jqQuery = q
	}
	return f, nil
}

// Print writes data to w.
func (f *Formatter) Print(w io.Writer, data interface{}) error {
	if f.jsonOut {
		return f.printJSON(w, data)
	}
	if f.plain {
		return f.printPlain(w, data)
	}
	return f.printDefault(w, data)
}

// Hint writes a message to stderr.
func (f *Formatter) Hint(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// PrintMessage writes a simple message to w.
func (f *Formatter) PrintMessage(w io.Writer, msg string) error {
	if f.jsonOut {
		return json.NewEncoder(w).Encode(map[string]string{"message": msg})
	}
	_, err := fmt.Fprintln(w, msg)
	return err
}

func (f *Formatter) printJSON(w io.Writer, data interface{}) error {
	if f.jqQuery != nil {
		return f.applyJQ(w, data)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

func (f *Formatter) applyJQ(w io.Writer, data interface{}) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	var input interface{}
	if err := json.Unmarshal(raw, &input); err != nil {
		return err
	}

	iter := f.jqQuery.Run(input)
	for {
		v, ok := iter.Next()
		if !ok {
			break
		}
		if err, isErr := v.(error); isErr {
			return fmt.Errorf("jq error: %w", err)
		}
		out, err := json.Marshal(v)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, string(out))
	}
	return nil
}

func (f *Formatter) printPlain(w io.Writer, data interface{}) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	defer tw.Flush()

	switch v := data.(type) {
	case *model.TaskListResponse:
		for _, t := range v.Data {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", t.ID, t.Status, t.Metadata.TaskTitle, t.Model)
		}
	case *model.Task:
		printConversation(w, v, false)
	case *model.CreateTaskResponse:
		fmt.Fprintf(tw, "%s\t%s\t%s\n", v.TaskID, v.TaskTitle, v.TaskURL)
	case *model.ProjectListResponse:
		for _, p := range v.Data {
			fmt.Fprintf(tw, "%s\t%s\t%s\n", p.ID, p.Name, p.Instruction)
		}
	case *model.Project:
		fmt.Fprintf(tw, "%s\t%s\t%s\n", v.ID, v.Name, v.Instruction)
	case *model.FileListResponse:
		for _, file := range v.Data {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", file.ID, file.Filename, file.Status, file.CreatedAt)
		}
	case *model.File:
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", v.ID, v.Filename, v.Status, v.CreatedAt)
	case *model.FileCreateResponse:
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", v.ID, v.Filename, v.UploadURL, v.UploadExpiresAt)
	case *model.CreateWebhookResponse:
		fmt.Fprintf(tw, "%s\n", v.WebhookID)
	case *model.DeleteResponse:
		fmt.Fprintf(tw, "%s\t%v\n", v.ID, v.Deleted)
	case *model.ConnectorListResponse:
		for _, c := range v.Connectors {
			fmt.Fprintf(tw, "%s\t%s\t%s\n", c.UID, c.Name, c.Brief)
		}
	default:
		enc := json.NewEncoder(tw)
		return enc.Encode(data)
	}
	return nil
}

func (f *Formatter) printDefault(w io.Writer, data interface{}) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	defer tw.Flush()

	switch v := data.(type) {
	case *model.TaskListResponse:
		fmt.Fprintf(tw, "ID\tSTATUS\tTITLE\tMODEL\n")
		for _, t := range v.Data {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", t.ID, t.Status, t.Metadata.TaskTitle, t.Model)
		}
	case *model.Task:
		printConversation(w, v, true)
	case *model.CreateTaskResponse:
		fmt.Fprintf(tw, "TASK_ID\tTITLE\tURL\n")
		fmt.Fprintf(tw, "%s\t%s\t%s\n", v.TaskID, v.TaskTitle, v.TaskURL)
	case *model.ProjectListResponse:
		fmt.Fprintf(tw, "ID\tNAME\tINSTRUCTION\n")
		for _, p := range v.Data {
			fmt.Fprintf(tw, "%s\t%s\t%s\n", p.ID, p.Name, p.Instruction)
		}
	case *model.Project:
		fmt.Fprintf(tw, "ID\tNAME\tINSTRUCTION\n")
		fmt.Fprintf(tw, "%s\t%s\t%s\n", v.ID, v.Name, v.Instruction)
	case *model.FileListResponse:
		fmt.Fprintf(tw, "ID\tFILENAME\tSTATUS\tCREATED_AT\n")
		for _, file := range v.Data {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", file.ID, file.Filename, file.Status, file.CreatedAt)
		}
	case *model.File:
		fmt.Fprintf(tw, "ID\tFILENAME\tSTATUS\tCREATED_AT\n")
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", v.ID, v.Filename, v.Status, v.CreatedAt)
	case *model.FileCreateResponse:
		fmt.Fprintf(tw, "ID\tFILENAME\tUPLOAD_URL\tEXPIRES_AT\n")
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", v.ID, v.Filename, v.UploadURL, v.UploadExpiresAt)
	case *model.CreateWebhookResponse:
		fmt.Fprintf(tw, "WEBHOOK_ID\n")
		fmt.Fprintf(tw, "%s\n", v.WebhookID)
	case *model.DeleteResponse:
		fmt.Fprintf(tw, "ID\tDELETED\n")
		fmt.Fprintf(tw, "%s\t%v\n", v.ID, v.Deleted)
	case *model.ConnectorListResponse:
		fmt.Fprintf(tw, "UUID\tNAME\tDESCRIPTION\n")
		for _, c := range v.Connectors {
			fmt.Fprintf(tw, "%s\t%s\t%s\n", c.UID, c.Name, c.Brief)
		}
	default:
		enc := json.NewEncoder(tw)
		return enc.Encode(data)
	}
	return nil
}

func printConversation(w io.Writer, task *model.Task, showHeader bool) {
	if showHeader {
		fmt.Fprintf(w, "[%s] %s (%s)\n", task.Status, task.Metadata.TaskTitle, task.ID)
		if task.Metadata.TaskURL != "" {
			fmt.Fprintf(w, "%s\n", task.Metadata.TaskURL)
		}
		fmt.Fprintln(w, strings.Repeat("-", 60))
	}

	for _, msg := range task.Output {
		hasContent := false
		for _, c := range msg.Content {
			if c.Text != "" || c.FileName != "" {
				hasContent = true
				break
			}
		}
		if !hasContent {
			continue
		}

		role := strings.ToUpper(msg.Role[:1]) + msg.Role[1:]
		fmt.Fprintf(w, "\n%s:\n", role)

		for _, c := range msg.Content {
			if c.Text != "" {
				fmt.Fprintln(w, c.Text)
			}
			if c.FileName != "" {
				if c.FileURL != "" {
					fmt.Fprintf(w, "[%s](%s)\n", c.FileName, c.FileURL)
				} else {
					fmt.Fprintf(w, "[%s]\n", c.FileName)
				}
			}
		}
	}
}
