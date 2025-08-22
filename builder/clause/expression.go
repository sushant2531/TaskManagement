package clause

import (
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm/clause"
)

type ILike clause.Eq

func (iLike ILike) Build(builder clause.Builder) {
	builder.WriteQuoted(iLike.Column)
	_, err := builder.WriteString(" ILIKE ")
	if err != nil {
		log.Warn(err.Error())
	}
	builder.AddVar(builder, iLike.Value)
}

func (iLike ILike) NegationBuild(builder clause.Builder) {
	builder.WriteQuoted(iLike.Column)
	_, err := builder.WriteString(" NOT ILIKE ")
	if err != nil {
		log.Warn(err.Error())
	}
	builder.AddVar(builder, iLike.Value)
}
