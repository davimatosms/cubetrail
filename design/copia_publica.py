"""Gera design/CubeTrail.figcraft, a cópia pública do arquivo de trabalho do FigCraft.

Uso: python3 design/copia_publica.py ~/Documents/CubeTrail.figcraft

O arquivo de trabalho guarda páginas antigas ("Archive"), algumas com telas de outros
produtos, e o post de lançamento, que ainda não saiu. O repositório é público, então a
cópia deixa essas páginas de fora.
"""
import json
import pathlib
import re
import sys
import zipfile

FORA = ("Archive", "25 · Launch posts")
DESTINO = pathlib.Path(__file__).parent / "CubeTrail.figcraft"


def copiar(origem, destino):
    with zipfile.ZipFile(origem) as entrada:
        doc = json.loads(entrada.read("document.json"))
        nos = doc["nodes"]
        doc["pages"] = [p for p in doc["pages"] if not nos[str(p)]["name"].startswith(FORA)]
        ficam = {}
        fila = list(doc["pages"])
        while fila:
            no = nos[str(fila.pop())]
            ficam[str(no["id"])] = no
            fila += no.get("children", [])
        doc["nodes"] = ficam
        if doc["current_page"] not in doc["pages"]:
            doc["current_page"] = doc["pages"][0]
        texto = json.dumps(ficam)
        doc["imageIndex"] = [i for i in doc["imageIndex"] if i["hash"] in texto]
        assert '"exemplo-' not in texto, "há telas de outros produtos em uma página atual"
        pessoal = re.search(r"/Users/(?!me/)\w+|[\w.+-]+@[\w-]+\.[a-z]{2,}", texto)
        assert not pessoal, f"há dado pessoal em uma página atual: {pessoal[0]}"
        # Os objetos apontam para os vetores pela posição na lista.
        usados = sorted({n["vectorRef"] for n in ficam.values() if "vectorRef" in n})
        posicao = {antiga: nova for nova, antiga in enumerate(usados)}
        doc["vectors"] = [doc["vectors"][v] for v in usados]
        for no in ficam.values():
            if "vectorRef" in no:
                no["vectorRef"] = posicao[no["vectorRef"]]
        with zipfile.ZipFile(destino, "w", zipfile.ZIP_DEFLATED) as saida:
            saida.writestr("document.json", json.dumps(doc, ensure_ascii=False, separators=(",", ":")))
            for imagem in doc["imageIndex"]:
                saida.writestr("images/" + imagem["hash"], entrada.read("images/" + imagem["hash"]))
    return len(doc["pages"]), len(ficam)


if __name__ == "__main__":
    paginas, objetos = copiar(pathlib.Path(sys.argv[1]).expanduser(), DESTINO)
    print(f"{DESTINO.name}: {paginas} páginas, {objetos} objetos, {DESTINO.stat().st_size // 1_000_000} MB")
