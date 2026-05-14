import http from 'k6/http';

export const options = {
  vus: 5,
  duration: '2m',
};

export default function () {
    http.get('http://localhost:5001/api/block/000000000000000015dc777b3ff2611091336355d3f0ee9766a2cf3be8e4b1ce');
}
