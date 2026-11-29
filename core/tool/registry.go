
package tool


type Tool interface {
	Name()  string
	Description() string
	Run(ctx context.Context, args json.RawMessage) (json.RawMessage, error)
}