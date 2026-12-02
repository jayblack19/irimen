import * as THREE from 'three';
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';
import { STLLoader } from 'three/addons/loaders/STLLoader.js';

const box = document.getElementById('viewer');
const btn = document.querySelector('.thumb-3d');
let started = false;

function start() {
  if (started) return;
  started = true;
  const renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true });
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
  box.appendChild(renderer.domElement);

  const scene = new THREE.Scene();
  const camera = new THREE.PerspectiveCamera(40, 1, 0.1, 10000);
  scene.add(new THREE.HemisphereLight(0xffffff, 0x445566, 1.6));
  const sun = new THREE.DirectionalLight(0xffffff, 1.6);
  sun.position.set(1, 2, 1.5);
  scene.add(sun);

  const controls = new OrbitControls(camera, renderer.domElement);
  controls.enableDamping = true;
  controls.autoRotate = true;
  controls.autoRotateSpeed = 1.5;
  controls.addEventListener('start', () => { controls.autoRotate = false; });

  function resize() {
    const w = box.clientWidth, h = box.clientHeight;
    renderer.setSize(w, h);
    camera.aspect = w / h;
    camera.updateProjectionMatrix();
  }
  new ResizeObserver(resize).observe(box);
  resize();

  new STLLoader().load(box.dataset.src, (geometry) => {
    geometry.computeVertexNormals();
    geometry.center();
    geometry.rotateX(-Math.PI / 2); // most slicers use Z-up
    const mesh = new THREE.Mesh(geometry, new THREE.MeshStandardMaterial({ color: 0xff5a36, roughness: 0.55, metalness: 0.05 }));
    scene.add(mesh);
    geometry.computeBoundingSphere();
    const r = geometry.boundingSphere.radius;
    camera.position.set(r * 1.6, r * 1.2, r * 2.2);
    camera.near = r / 100;
    camera.far = r * 100;
    camera.updateProjectionMatrix();
    controls.target.set(0, 0, 0);
  });

  renderer.setAnimationLoop(() => {
    controls.update();
    renderer.render(scene, camera);
  });
}

btn?.addEventListener('click', () => {
  const img = document.getElementById('mainImg');
  if (img) img.hidden = true;
  box.hidden = false;
  start();
});

// No photos? Show the 3D preview right away.
if (!document.getElementById('mainImg')) btn?.click();
