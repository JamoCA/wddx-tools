package render

const pageCSS = `
body { font-family: Segoe UI, sans-serif; font-size: 14px; margin: 16px; }
h1 { font-size: 18px; }
.grid { max-height: 70vh; overflow: auto; border: 1px solid #ccc; margin: 8px 0; }
table { border-collapse: collapse; }
th, td { border: 1px solid #ccc; padding: 3px 8px; text-align: left; white-space: nowrap; }
thead th { position: sticky; top: 0; background: #e8e8e8; z-index: 1; cursor: pointer; user-select: none; }
th.rownum, td.rownum { color: #888; text-align: right; cursor: default; background: #f0f0f0; }
tbody tr:nth-child(even) td { background: #f7f7f7; }
tbody tr:nth-child(even) td.rownum { background: #ebebeb; }
details { margin-left: 16px; }
summary { cursor: pointer; font-weight: 600; }
.leaf { margin-left: 32px; font-family: Consolas, monospace; }
.toolbar { margin: 6px 0; }
.toolbar a.dl, .toolbar button { display: inline-block; margin: 2px 4px 2px 0; padding: 2px 8px;
	border: 1px solid #999; background: #f4f4f4; border-radius: 3px; text-decoration: none;
	color: #000; cursor: pointer; font-size: 13px; }
.filter { margin: 4px 0; padding: 3px 6px; width: 240px; }
.status { color: #666; margin: 4px 0; }
`

const pageJS = `
function bodyRows(table){ return Array.prototype.slice.call(table.tBodies[0].rows); }
function dataCells(row){ return Array.prototype.slice.call(row.cells, 1); }
function renumber(table){
	var n = 1;
	bodyRows(table).forEach(function(r){
		if (r.style.display === 'none') { r.cells[0].textContent = ''; return; }
		r.cells[0].textContent = n++;
	});
}
document.addEventListener('click', function(e){
	var th = e.target.closest('th');
	if (!th || th.classList.contains('rownum')) return;
	var table = th.closest('table');
	var idx = Array.prototype.indexOf.call(th.parentNode.children, th);
	var dir = th.dataset.dir === 'asc' ? -1 : 1;
	th.dataset.dir = dir === 1 ? 'asc' : 'desc';
	var rows = bodyRows(table);
	// Decide the comparison basis once per column, not per pair, so the
	// comparator is a valid strict weak ordering (transitive). A column is
	// numeric only if every cell being sorted is non-empty and a full
	// numeric value (Number(), not parseFloat, so "8a" is rejected instead
	// of silently parsing as 8). Mirrors internal/gridmodel's Visible().
	var numeric = rows.every(function(r){
		var t = r.cells[idx].textContent;
		return t !== '' && !isNaN(Number(t));
	});
	rows.sort(function(a, b){
		var x = a.cells[idx].textContent, y = b.cells[idx].textContent;
		if (dir < 0) { var tmp = x; x = y; y = tmp; }
		if (numeric) return Number(x) - Number(y);
		return x.toLowerCase() < y.toLowerCase() ? -1 : (x.toLowerCase() > y.toLowerCase() ? 1 : 0);
	});
	var tb = table.tBodies[0];
	rows.forEach(function(r){ tb.appendChild(r); });
	renumber(table);
});
document.addEventListener('input', function(e){
	if (!e.target.classList.contains('filter')) return;
	var q = e.target.value.toLowerCase();
	var table = document.querySelector('table[data-q="' + e.target.dataset.q + '"]');
	bodyRows(table).forEach(function(r){
		var show = q === '' || dataCells(r).some(function(c){
			return c.textContent.toLowerCase().indexOf(q) >= 0;
		});
		r.style.display = show ? '' : 'none';
	});
	renumber(table);
});
document.addEventListener('click', function(e){
	var btn = e.target.closest('button.xlsx');
	if (!btn) return;
	var qd = window.__WDDX_Q[btn.dataset.q];
	var aoa = [qd.cols];
	qd.rows.forEach(function(row){
		aoa.push(row.map(function(v, i){
			if (v === null) return null;
			if (qd.types[i] === 'date') return new Date(v);
			return v;
		}));
	});
	var ws = XLSX.utils.aoa_to_sheet(aoa);
	var wb = XLSX.utils.book_new();
	XLSX.utils.book_append_sheet(wb, ws, 'Sheet1');
	XLSX.writeFile(wb, btn.dataset.name);
});
Array.prototype.forEach.call(document.querySelectorAll('table[data-q]'), renumber);
`
