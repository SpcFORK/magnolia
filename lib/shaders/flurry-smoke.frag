// From orta/flurry b55a65208b89c6e68756475b58999a419cbfb5b5, flurry.js.
// BSD-3-Clause: see licenses/FLURRY-BSD-3-CLAUSE.txt.
  precision mediump float;
  varying vec2 vTexCoord;
  varying vec4 vColor;
  uniform sampler2D uTexture;
  void main() {
    vec4 tex = texture2D(uTexture, vTexCoord);
    gl_FragColor = vec4(vColor.rgb * tex.r * 2.5, vColor.a * tex.g * 1.5);
  }
