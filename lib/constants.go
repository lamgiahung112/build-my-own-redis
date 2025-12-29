package lib

const (
	cr = '\r'
	lf = '\n'
	sp = ' '
)

type datatype int

const (
	simpleStringDatatype datatype = iota + 1
	simpleErrorDatatype
	integerDatatype
	bulkStringDatatype
	nullDatatype
	booleanDatatype
	doubleDatatype
	bigNumberDatatype
)

var dataTypeMap = map[byte]datatype{
	'+': simpleStringDatatype,
	'-': simpleErrorDatatype,
	':': integerDatatype,
	'$': bulkStringDatatype,
	'_': nullDatatype,
	'#': booleanDatatype,
	',': doubleDatatype,
	'(': bigNumberDatatype,
}

var firstByteMap = map[datatype]byte{
	simpleStringDatatype: '+',
	simpleErrorDatatype:  '-',
	integerDatatype:      ':',
	bulkStringDatatype:   '$',
	nullDatatype:         '_',
	booleanDatatype:      '#',
	doubleDatatype:       ',',
	bigNumberDatatype:    '(',
}
