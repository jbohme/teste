package authenticate_voter

import "context"

type clientIPKey struct{}

// ContextWithClientIP associa o IP do cliente ao contexto (bloqueio por par instituicao+IP).
func ContextWithClientIP(ctx context.Context, ip string) context.Context {
	if ip == "" {
		ip = "unknown"
	}
	return context.WithValue(ctx, clientIPKey{}, ip)
}

// ClientIPFromContext retorna o IP injetado pela camada HTTP.
func ClientIPFromContext(ctx context.Context) string {
	v, _ := ctx.Value(clientIPKey{}).(string)
	if v == "" {
		return "unknown"
	}
	return v
}
