package plan

import (
	"testing"

	"github.com/pritam-ago/unbotch/internal/testkit"
)

// A Streamlit or Gradio app is started its own way, unless a backend is what the folder runs.
func TestPythonUI(t *testing.T) {
	const st = "import streamlit as st\nst.title('x')\n"
	for name, c := range map[string]struct {
		files map[string]string
		run   string
		port  int
	}{
		"streamlit":        {map[string]string{"requirements.txt": "streamlit\npandas\n", "app.py": st + "if __name__ == '__main__':\n    pass\n", "pages/2_more.py": st}, "streamlit run app.py", 8501},
		"streamlit in src": {map[string]string{"requirements.txt": "streamlit\n", "src/dash.py": st, ".streamlit/config.toml": "[server]\nport = 9000\n"}, "streamlit run src/dash.py", 9000},
		"uv":               {map[string]string{"pyproject.toml": "[project]\ndependencies=['streamlit']\n", "uv.lock": "", "main.py": st}, "uv run streamlit run main.py", 8501},
		"gradio":           {map[string]string{"requirements.txt": "gradio\n", "app.py": "import gradio as gr\ndemo = gr.Interface()\ndemo.launch(server_port=7000)\n"}, "python app.py", 7000},
		"with fastapi":     {map[string]string{"requirements.txt": "streamlit\nfastapi\n", "ui.py": st, "main.py": "from fastapi import FastAPI\napp = FastAPI()\n"}, "uvicorn main:app --reload", 8000},
	} {
		pl := ScanProject(testkit.Setup(t, c.files))
		if len(pl.Parts) != 1 || pl.Parts[0].Run != c.run || pl.Parts[0].Port != c.port {
			t.Errorf("%s: %+v", name, pl.Parts)
			for _, p := range pl.Parts {
				t.Logf("%+v", *p)
			}
		}
	}
}
