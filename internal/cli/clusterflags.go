package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/glnreddy421/klew/v2/internal/kube"
)

// checkTimeout bounds a one-off check such as klew reach.
const checkTimeout = time.Minute

const wrapWidth = 96

// clusterFlags are the flags every one-off check shares.
type clusterFlags struct {
	kubeconfig, context, output string
}

func (c *clusterFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&c.kubeconfig, "kubeconfig", "", "kubeconfig path (default: KUBECONFIG or ~/.kube/config)")
	fs.StringVar(&c.context, "context", "", "kube context (default: kubeconfig current-context)")
	fs.StringVar(&c.output, "o", "text", "output: text or json")
}

// parseMixed parses args with flags before or after the positional ones,
// which it returns. code >= 0 means stop with that exit status.
func parseMixed(fs *flag.FlagSet, args []string) (rest []string, code int) {
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, 0
			}
			return nil, ExitUsage
		}
		if fs.NArg() == 0 {
			return rest, -1
		}
		rest = append(rest, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

// connect builds the client and a context that ends on Ctrl-C or timeout.
func (c clusterFlags) connect(namespace string) (*kube.Client, context.Context, func(), error) {
	kube.InitNetworkProxyFromEnv()
	client, err := kube.NewFromFlags(c.kubeconfig, c.context, namespace)
	if err != nil {
		return nil, nil, nil, err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	return client, ctx, func() { cancel(); stop() }, nil
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// usageFail prints a usage error for cmd.
func usageFail(stderr io.Writer, cmd, format string, args ...any) int {
	fmt.Fprintf(stderr, "klew %s: %s\nRun klew %s -h for usage.\n", cmd, fmt.Sprintf(format, args...), cmd)
	return ExitUsage
}

// wrapped writes s indented by two spaces, broken at spaces near wrapWidth columns.
func wrapped(w io.Writer, s string) {
	line := ""
	for _, word := range strings.Fields(s) {
		if line != "" && len(line)+1+len(word) > wrapWidth {
			fmt.Fprintln(w, "  "+line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	if line != "" {
		fmt.Fprintln(w, "  "+line)
	}
}
