// The browser adapter of package gl. The canvas only exists between Open and
// Close. One triangle covers it, and the shader from Go fills the pixels.
export default ({ find, fire }) => {
	const open = {};
	const close = (e, s = open[e.ID]) => {
		if (!s || s != open[e.ID]) return;
		delete open[e.ID];
		s.sizes.disconnect();
		s.canvas.remove();
		// Gives the memory back now, not when the browser cleans up.
		s.gl?.getExtension("WEBGL_lose_context")?.loseContext();
	};
	const draw = (s) => {
		const { gl, canvas } = s;
		if (!s.values) return;
		canvas.width = Math.max(1, Math.round(canvas.clientWidth * devicePixelRatio));
		canvas.height = Math.max(1, Math.round(canvas.clientHeight * devicePixelRatio));
		gl.viewport(0, 0, canvas.width, canvas.height);
		gl.uniform2f(gl.getUniformLocation(s.program, "size"), canvas.width, canvas.height);
		gl.uniform1fv(gl.getUniformLocation(s.program, "values"), s.values);
		gl.drawArrays(gl.TRIANGLES, 0, 3);
	};
	return {
		"gl.open": (e) => {
			close(e);
			const canvas = document.createElement("canvas");
			const s = (open[e.ID] = { canvas, sizes: new ResizeObserver(() => draw(s)) });
			const tell = (OK, Body) => open[e.ID] == s && fire("surface", { ID: e.ID, OK, Body });
			const fail = (why) => {
				tell(false, why);
				close(e, s);
			};
			const gl = (s.gl = canvas.getContext("webgl2", { antialias: false, alpha: false }));
			if (!gl) return fail("no WebGL 2");
			find(e.ID).append(canvas);
			canvas.addEventListener("webglcontextlost", () => fail("the graphics card stopped"));
			const p = (s.program = gl.createProgram());
			const corner = "#version 300 es\nlayout(location=0)in vec2 at;void main(){gl_Position=vec4(at,0,1);}";
			for (const [kind, code] of [[gl.VERTEX_SHADER, corner], [gl.FRAGMENT_SHADER, e.Text]]) {
				const part = gl.createShader(kind);
				gl.shaderSource(part, code);
				gl.compileShader(part);
				gl.attachShader(p, part);
				if (!gl.getShaderParameter(part, gl.COMPILE_STATUS) && !gl.isContextLost()) return fail(gl.getShaderInfoLog(part) || "the graphics card stopped");
			}
			gl.linkProgram(p);
			if (!gl.getProgramParameter(p, gl.LINK_STATUS)) return fail(gl.getProgramInfoLog(p) || "the graphics card stopped");
			gl.useProgram(p);
			// Chromium of 2020 draws nothing without a buffer when it has no graphics card.
			gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
			gl.bufferData(gl.ARRAY_BUFFER, Float32Array.of(-1, -1, 3, -1, -1, 3), gl.STATIC_DRAW);
			gl.enableVertexAttribArray(0);
			gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0);
			s.sizes.observe(canvas);
			tell(true, "");
		},
		"gl.draw": (e) => {
			const s = open[e.ID];
			if (!s) return;
			// A Go slice turns into an Array this way.
			s.values = e.List.toJSON();
			draw(s);
		},
		"gl.close": (e) => close(e),
	};
};
