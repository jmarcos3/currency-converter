# Currency Converter

Conversor de moedas de BRL para outras moedas via linha de comando, escrito em Go.

## Uso
```bash
./convert [valor_em_brl] [moeda_destino]
```

## Exemplos
```bash
./convert 10 USD   # 1.90
./convert 100 JPY  # 2980.90
./convert 50 EUR   # 8.14
```

## Moedas suportadas

- USD (Dólar americano)
- EUR (Euro)
- JPY (Iene japonês)
- GBP (Libra esterlina)
- AUD (Dólar australiano)
- CHF (Franco suíço)

## Build
```bash
go build -o convert.exe
```

## Taxas

As taxas estão no arquivo `rates.json` (última atualização: 10/03/2026). Edite o arquivo para atualizar os valores.