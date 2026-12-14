.PHONY: test demo serve grafico check assets

test:
	go test ./... -v

demo:
	./ara482 demo

serve:
	./ara482 serve

grafico:
	./ara482 grafico

assets:
	python3 tools/gerar_assets.py

check: test demo
	./ara482 grafico /tmp/ara482-grafico.svg
	diff assets/grafico.svg /tmp/ara482-grafico.svg
