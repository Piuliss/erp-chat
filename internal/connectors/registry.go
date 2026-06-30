package connectors

import (
	"github.com/Piuliss/erp-chat/internal/connectors/generic"
	"github.com/Piuliss/erp-chat/internal/connectors/lumi"
	"github.com/Piuliss/erp-chat/internal/erpsemantic"
)

type Registry struct {
	m map[string]erpsemantic.Connector
}

func NewRegistry() *Registry {
	r := &Registry{m: make(map[string]erpsemantic.Connector)}
	r.Register(lumi.New())
	r.Register(generic.New())
	return r
}

func (r *Registry) Register(c erpsemantic.Connector) { r.m[c.Type()] = c }

func (r *Registry) Get(t string) erpsemantic.Connector {
	if c, ok := r.m[t]; ok {
		return c
	}
	return r.m["generic_pg"]
}
