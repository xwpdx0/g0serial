// compartido
package spec

// nombres
const (
	FormatterJsonNet                   = "Json.NET"
	FormatterFastJson                  = "FastJson"
	FormatterJavaScriptSerializer      = "JavaScriptSerializer"
	FormatterXmlSerializer             = "XmlSerializer"
	FormatterDataContract              = "DataContractSerializer"
	FormatterYamlDotNet                = "YamlDotNet"
	FormatterXaml                      = "Xaml"
	FormatterBinaryFormatter           = "BinaryFormatter"
	FormatterLosFormatter              = "LosFormatter"
	FormatterSoapFormatter             = "SoapFormatter"
	FormatterNetDataContractSerializer = "NetDataContractSerializer"
)

// opciones
type Options struct {
	Minify        bool   // compactar el payload en una sola línea
	UseSimpleType bool   // --ust: quitar Version, Culture y PublicKeyToken del $type
	Output        string // raw | base64 | hex
	Variant       int    // --variant, para gadgets con varias versiones
}

// comando
type Command struct {
	FileName  string
	Arguments string
	HasArgs   bool
}

// dividir comando
func SplitCommand(s string, raw bool) Command {
	if raw {
		return Command{FileName: s}
	}
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' {
			return Command{FileName: s[:i], Arguments: s[i+1:], HasArgs: true}
		}
	}
	return Command{FileName: s}
}

// formatos
var OutputFormats = []string{"raw", "base64", "hex"}
