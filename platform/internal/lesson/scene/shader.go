package scene

// shader draws the Moon. It is a ball with mountains and craters that are
// computed for each pixel, so it stays sharp on any screen and there is no
// picture to download.
const shader = `#version 300 es
precision highp float;
uniform vec2 size;
uniform float values[2]; // the Moon's age and the viewer's place, both in turns
out vec4 color;
const float turn = 6.2831853;

float random(vec3 p) {
	uvec3 q = uvec3(ivec3(floor(p)) + 32768) * uvec3(1597334673u, 3812015801u, 2798796415u);
	uint n = (q.x ^ q.y ^ q.z) * 1597334673u;
	return float(n ^ (n >> 16)) / 4294967295.0;
}
float noise(vec3 p) {
	vec3 i = floor(p), f = p - i;
	f = f * f * (3.0 - 2.0 * f);
	vec2 e = vec2(0, 1);
	return mix(
		mix(mix(random(i), random(i + e.yxx), f.x), mix(random(i + e.xyx), random(i + e.yyx), f.x), f.y),
		mix(mix(random(i + e.xxy), random(i + e.yxy), f.x), mix(random(i + e.xyy), random(i + e.yyy), f.x), f.y), f.z);
}
// craters gives the height of round holes with a rim, one in most cells.
float craters(vec3 p) {
	vec3 i = floor(p - 0.5);
	float h = 0.0;
	for (int k = 0; k < 8; k++) {
		vec3 c = i + vec3(k & 1, k >> 1 & 1, k >> 2);
		float r = 0.16 + 0.3 * random(c + 71.0);
		vec3 middle = c + 0.5 + 0.35 * (vec3(random(c), random(c + 13.0), random(c + 29.0)) - 0.5);
		float d = length(p - middle) / r;
		h += r * (0.55 * exp(-14.0 * (d - 1.0) * (d - 1.0)) - 0.8 * smoothstep(1.05, 0.45, d));
	}
	return h;
}
float height(vec3 p) {
	return 0.5 * noise(4.0 * p) + 0.25 * noise(9.0 * p) + 0.12 * noise(21.0 * p) + 0.05 * noise(47.0 * p)
		+ 0.55 * craters(3.3 * p) + 0.22 * craters(8.0 * p + 5.0);
}
void main() {
	vec2 p = (gl_FragCoord.xy - 0.5 * size) / (0.44 * min(size.x, size.y));
	float d = dot(p, p);
	vec3 sky = vec3(0.0025, 0.004, 0.011);
	vec3 cell = vec3(floor(p * 46.0), 3.0);
	float star = random(cell);
	sky += vec3(0.8) * step(0.985, star) * smoothstep(0.09, 0.0, length(fract(p * 46.0) - 0.5) - 0.03);
	float edge = 1.5 * fwidth(length(p));
	float inside = smoothstep(1.0 + edge, 1.0, length(p));
	vec3 light = sky;
	if (inside > 0.0) {
		vec3 n = vec3(p, sqrt(max(0.0, 1.0 - d)));
		float a = turn * values[1];
		mat3 walk = mat3(cos(a), 0, -sin(a), 0, 1, 0, sin(a), 0, cos(a));
		n = normalize(walk * n);
		float h = height(n);
		vec2 e = vec2(0.004, 0);
		vec3 slope = vec3(height(n + e.xyy), height(n + e.yxy), height(n + e.yyx)) - h;
		vec3 up = normalize(n - 0.12 * (slope - n * dot(slope, n)) / e.x);
		float age = turn * values[0];
		vec3 sun = vec3(sin(age), 0, -cos(age));
		float day = smoothstep(-0.06, 0.12, dot(n, sun)) * max(0.0, dot(up, sun));
		float dark = smoothstep(0.42, 0.62, noise(1.7 * n + 4.0)); // the old seas of lava
		vec3 ground = mix(vec3(0.62, 0.6, 0.56), vec3(0.3, 0.3, 0.32), dark) * (0.75 + 0.5 * noise(30.0 * n));
		light = mix(sky, ground * (1.25 * day + vec3(0.004, 0.005, 0.008)), inside);
	}
	color = vec4(pow(light, vec3(1.0 / 2.2)), 1);
}
`
