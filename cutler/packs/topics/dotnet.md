# Topico: .NET / C# / Entity Framework Core

Escopo: padroes de precisao decimal, calculo financeiro, EF Core e runtime .NET.

## .NET / EF Core

- **Dinheiro/precisao**: `HasPrecision(18, 4)` sobre `decimal` no EF Core erradica erros de arredondamento em calculos fracionados.
- **Soma comercial**: aplicar `Math.Round(valor, 2, MidpointRounding.AwayFromZero)` em subtotais que envolvem multiplicacao (ex.: peso × preco) ANTES de somar ao total — somar em precisao maxima diverge centavos na cobranca final.

