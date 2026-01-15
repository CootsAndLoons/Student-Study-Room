      // Current selected period
      let currentPeriod = 'day';
      let studyChart = null;

      // Sample study data - replace with actual data from backend
      const studyData = generateSampleData();

      function generateSampleData() {
        const data = {};
        const today = new Date();
        for (let i = 365; i >= 0; i--) {
          const date = new Date(today);
          date.setDate(date.getDate() - i);
          const dateStr = date.toISOString().split('T')[0];
          // 30% chance of no study, otherwise random study time between 0 and 8 hours
          data[dateStr] = Math.random() < 0.3 ? 0 : Math.random() * 8;
        }
        return data;
      }

      // Get chart data based on period
      function getChartData(period) {
        const labels = [];
        const currentData = [];
        const barColors = [];
        
        let days;
        
        switch(period) {
          case 'day':
            days = 24; // 24 hours
            for (let i = days - 1; i >= 0; i--) {
              const hour = 24 - i;
              labels.push(`${hour}:00`);
              
              // For day view, we'll show hourly data (simulated)
              const currentHour = Math.random() * 0.5; // 0-30 min of study per hour
              
              currentData.push(currentHour.toFixed(2));
              barColors.push('rgba(40, 117, 166, 0.8)');
            }
            break;
            
          case 'week':
            days = 7;
            for (let i = days - 1; i >= 0; i--) {
              const date = new Date();
              date.setDate(date.getDate() - i);
              const dateStr = date.toISOString().split('T')[0];
              
              labels.push(date.toLocaleDateString('en-US', { weekday: 'short', month: 'short', day: 'numeric' }));
              
              const currentHours = (studyData[dateStr] || 0);
              
              currentData.push(currentHours.toFixed(1));
              barColors.push('rgba(40, 117, 166, 0.8)');
            }
            break;
            
          case 'month':
            days = 30;
            for (let i = days - 1; i >= 0; i--) {
              const date = new Date();
              date.setDate(date.getDate() - i);
              const dateStr = date.toISOString().split('T')[0];
              
              labels.push(date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' }));
              
              const currentHours = (studyData[dateStr] || 0);
              
              currentData.push(currentHours.toFixed(1));
              barColors.push('rgba(40, 117, 166, 0.8)');
            }
            break;
            
          case 'year':
            days = 12; // 12 months
            for (let i = days - 1; i >= 0; i--) {
              const date = new Date();
              date.setMonth(date.getMonth() - i);
              
              labels.push(date.toLocaleDateString('en-US', { month: 'short', year: 'numeric' }));
              
              // Sum up all days in the month
              let currentMonthHours = 0;
              
              const daysInMonth = new Date(date.getFullYear(), date.getMonth() + 1, 0).getDate();
              for (let day = 1; day <= daysInMonth; day++) {
                const currentMonthDate = new Date(date.getFullYear(), date.getMonth(), day);
                const currentMonthDateStr = currentMonthDate.toISOString().split('T')[0];
                currentMonthHours += (studyData[currentMonthDateStr] || 0);
              }
              
              currentData.push(currentMonthHours.toFixed(1));
              barColors.push('rgba(40, 117, 166, 0.8)');
            }
            break;
        }
        
        return { labels, currentData, barColors };
      }

      function getCurrentLabel(period) {
        switch(period) {
          case 'day': return 'Today';
          case 'week': return 'This Week';
          case 'month': return 'This Month';
          case 'year': return 'This Year';
          default: return 'Current Period';
        }
      }

      function getPreviousLabel(period) {
        switch(period) {
          case 'day': return 'Yesterday';
          case 'week': return 'Last Week';
          case 'month': return 'Last Month';
          case 'year': return 'Last Year';
          default: return 'Previous Period';
        }
      }

      function updateChart(period) {
        if (studyChart) {
          const { labels, currentData, barColors } = getChartData(period);
          
          studyChart.data.labels = labels;
          studyChart.data.datasets[0].label = getCurrentLabel(period);
          studyChart.data.datasets[0].data = currentData;
          studyChart.data.datasets[0].backgroundColor = barColors;
          studyChart.data.datasets[0].borderColor = barColors.map(color => color.replace('0.8', '1'));
          
          studyChart.update();
        }
      }

      // Initialize Chart
      function initChart(period = 'day') {
        const ctx = document.getElementById('studyChart').getContext('2d');
        const { labels, currentData, barColors } = getChartData(period);

        studyChart = new Chart(ctx, {
          type: 'bar',
          data: {
            labels: labels,
            datasets: [{
              label: getCurrentLabel(period),
              data: currentData,
              backgroundColor: barColors,
              borderColor: barColors.map(color => color.replace('0.8', '1')),
              borderWidth: 2,
              borderRadius: 6,
              barPercentage: 0.9,
              categoryPercentage: 0.8,
            }]
          },
          options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
              legend: {
                display: false
              }
            },
            scales: {
              y: {
                beginAtZero: true,
                ticks: {
                  callback: function(value) {
                    return value + 'h';
                  }
                }
              }
            }
          }
        });
      }

      // Initialize Heatmap (GitHub style)
      function initHeatmap() {
        const heatmap = document.getElementById('heatmap');
        const tooltip = document.getElementById('heatmapTooltip');
        
        // Clear existing heatmap
        heatmap.innerHTML = '';
        
        // Default: last 52 weeks
        const today = new Date();
        const endDate = new Date(today);
        const startDate = new Date(today);
        startDate.setDate(startDate.getDate() - 364);
        
        // Adjust to start on Sunday
        const dayOfWeek = startDate.getDay();
        if (dayOfWeek !== 0) {
          startDate.setDate(startDate.getDate() - dayOfWeek);
        }
        
        // Calculate total days
        const totalDays = Math.ceil((endDate - startDate) / (1000 * 60 * 60 * 24)) + 1;
        
        // Dynamic sizing based on number of days
        let squareSize, rowGap, columnGap;
        if (totalDays <= 30) {
          // Very few days (up to ~1 month): largest squares
          squareSize = 25;
          rowGap = 3;
          columnGap = 3;
        } else if (totalDays <= 100) {
          // Medium range (up to ~3 months): bigger squares
          squareSize = 20;
          rowGap = 3;
          columnGap = 3;
        } else {
          // Many days (more than 3 months): default size
          squareSize = 15;
          rowGap = 2;
          columnGap = 2;
        }
        
        // Apply dynamic sizing to heatmap container
        heatmap.style.rowGap = `${rowGap}px`;
        heatmap.style.columnGap = `${columnGap}px`;
        heatmap.style.gridTemplateRows = `repeat(7, ${squareSize}px)`;
        
        let currentDate = new Date(startDate);
        
        // Create all days
        while (currentDate <= endDate) {
          const dayDiv = document.createElement('div');
          dayDiv.className = 'heatmap-day';
          
          // Apply dynamic size
          dayDiv.style.width = `${squareSize}px`;
          dayDiv.style.height = `${squareSize}px`;
          
          const dateStr = currentDate.toISOString().split('T')[0];
          const hours = studyData[dateStr] || 0;
          
          // Determine color level
          let level = 0;
          if (hours === 0) level = 0;
          else if (hours < 2) level = 1;
          else if (hours < 4) level = 2;
          else if (hours < 6) level = 3;
          else level = 4;
          
          dayDiv.classList.add(`level-${level}`);
          
          // Store date for tooltip
          const displayDate = new Date(currentDate);
          
          // Add hover tooltip
          dayDiv.addEventListener('mouseenter', (e) => {
            const formattedDate = displayDate.toLocaleDateString('en-US', { 
              weekday: 'short',
              month: 'short', 
              day: 'numeric',
              year: 'numeric'
            });
            tooltip.textContent = `${formattedDate}: ${hours.toFixed(1)} hours`;
            tooltip.style.display = 'block';
            tooltip.style.left = (e.clientX - 500) + 'px';
            tooltip.style.top = (e.clientY + 200) + 'px';
          });
          
          dayDiv.addEventListener('mousemove', (e) => {
            tooltip.style.left = (e.clientX - 500) + 'px';
            tooltip.style.top = (e.clientY + 20) + 'px';
          });
          
          dayDiv.addEventListener('mouseleave', () => {
            tooltip.style.display = 'none';
          });
          
          heatmap.appendChild(dayDiv);
          currentDate.setDate(currentDate.getDate() + 1);
        }
      }

      // Calculate statistics
      function calculateStats(period = 'week') {
        const values = Object.values(studyData);
        const total = values.reduce((sum, val) => sum + val, 0);
        
        // Special handling for Day tab
        if (period === 'day') {
          // Simulated data for today's session
          const totalSeconds = Math.floor(Math.random() * 7200); // 0-2 hours in seconds
          const maxStreakSeconds = Math.floor(Math.random() * totalSeconds); // Max streak less than total
          
          // Random start time (between 8am and 6pm)
          const startHour = 8 + Math.floor(Math.random() * 10);
          const startMinute = Math.floor(Math.random() * 60);
          
          // End time (after start time)
          const endHour = startHour + Math.floor(Math.random() * 3);
          const endMinute = Math.floor(Math.random() * 60);
          
          // Format time as HH:MM:SS
          const formatTime = (seconds) => {
            const h = Math.floor(seconds / 3600);
            const m = Math.floor((seconds % 3600) / 60);
            const s = seconds % 60;
            return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
          };
          
          // Format clock time as HH:MM
          const formatClock = (hour, minute) => {
            return `${String(hour).padStart(2, '0')}:${String(minute).padStart(2, '0')}`;
          };
          
          // Update stat cards for day view
          document.getElementById('totalHours').textContent = formatTime(totalSeconds);
          document.querySelector('.stat-card:nth-child(1) .stat-label').textContent = 'Total Today';
          document.querySelector('.stat-card:nth-child(1) .stat-comparison').textContent = 'Today\'s session';
          
          // Show second stat card for day
          document.querySelector('.stat-card:nth-child(2)').style.display = 'block';
          
          document.getElementById('thisWeek').textContent = formatTime(maxStreakSeconds);
          document.querySelector('.stat-card:nth-child(2) .stat-label').textContent = 'Max Streak';
          document.getElementById('weekComparison').textContent = 'Longest focus session';
          document.getElementById('weekComparison').className = 'stat-comparison neutral';
          
          document.getElementById('avgDaily').textContent = formatClock(startHour, startMinute);
          document.querySelector('.stat-card:nth-child(3) .stat-label').textContent = 'Started';
          document.getElementById('avgComparison').textContent = 'First session today';
          document.getElementById('avgComparison').className = 'stat-comparison neutral';
          
          document.getElementById('currentStreak').textContent = formatClock(endHour, endMinute);
          document.querySelector('.stat-card:nth-child(4) .stat-label').textContent = 'Last End';
          document.getElementById('streakMessage').textContent = 'Most recent session';
          document.getElementById('streakMessage').className = 'stat-comparison neutral';
          
          return;
        }
        
        // Original logic for other periods
        let currentPeriodData = [];
        let previousPeriodData = [];
        let periodLabel = '';
        let comparisonLabel = '';
        let totalLabel = 'Total Hours';
        let totalComparison = 'For the year';
        
        switch(period) {
          case 'week':
            // This week (last 7 days) vs Previous week
            for (let i = 6; i >= 0; i--) {
              const date = new Date();
              date.setDate(date.getDate() - i);
              const dateStr = date.toISOString().split('T')[0];
              currentPeriodData.push(studyData[dateStr] || 0);
            }
            
            for (let i = 13; i >= 7; i--) {
              const date = new Date();
              date.setDate(date.getDate() - i);
              const dateStr = date.toISOString().split('T')[0];
              previousPeriodData.push(studyData[dateStr] || 0);
            }
            periodLabel = 'This Week';
            comparisonLabel = 'last week';
            totalLabel = 'Total Week';
            totalComparison = 'Last 7 days';
            break;
            
          case 'month':
            // This month (last 30 days) vs Previous month
            for (let i = 29; i >= 0; i--) {
              const date = new Date();
              date.setDate(date.getDate() - i);
              const dateStr = date.toISOString().split('T')[0];
              currentPeriodData.push(studyData[dateStr] || 0);
            }
            
            for (let i = 59; i >= 30; i--) {
              const date = new Date();
              date.setDate(date.getDate() - i);
              const dateStr = date.toISOString().split('T')[0];
              previousPeriodData.push(studyData[dateStr] || 0);
            }
            periodLabel = 'This Month';
            comparisonLabel = 'last month';
            totalLabel = 'Total Month';
            totalComparison = 'Last 30 days';
            break;
            
          case 'year':
            // This year (last 365 days) vs Previous year
            for (let i = 364; i >= 0; i--) {
              const date = new Date();
              date.setDate(date.getDate() - i);
              const dateStr = date.toISOString().split('T')[0];
              currentPeriodData.push(studyData[dateStr] || 0);
            }
            
            for (let i = 729; i >= 365; i--) {
              const date = new Date();
              date.setDate(date.getDate() - i);
              const dateStr = date.toISOString().split('T')[0];
              previousPeriodData.push(studyData[dateStr] || 0);
            }
            periodLabel = 'This Year';
            comparisonLabel = 'last year';
            totalLabel = 'Total Hours';
            totalComparison = 'For the year';
            break;
        }
        
        const currentTotal = currentPeriodData.reduce((sum, val) => sum + val, 0);
        const previousTotal = previousPeriodData.reduce((sum, val) => sum + val, 0);
        const difference = currentTotal - previousTotal;
        
        // Daily average for current period
        const avgCurrent = currentTotal / currentPeriodData.length;
        const avgPrevious = previousTotal / previousPeriodData.length;
        const avgDifference = avgCurrent - avgPrevious;
        
        // Streak (randomized 0-9 for demo)
        let streak = Math.floor(Math.random() * 10);
        
        // Update UI - restore original labels
        document.querySelector('.stat-card:nth-child(1) .stat-label').textContent = totalLabel;
        document.querySelector('.stat-card:nth-child(1) .stat-comparison').textContent = totalComparison;
        
        // Hide second stat card for week/month/year (it's redundant)
        document.querySelector('.stat-card:nth-child(2)').style.display = 'none';
        
        document.querySelector('.stat-card:nth-child(3) .stat-label').textContent = 'Daily Average';
        
        document.querySelector('.stat-card:nth-child(4) .stat-label').textContent = 'Highest Streak';
        
        // For year tab, show total of all data; for week/month, show period total
        if (period === 'year') {
          document.getElementById('totalHours').textContent = total.toFixed(0);
        } else {
          document.getElementById('totalHours').textContent = currentTotal.toFixed(1) + 'h';
        }
        
        document.getElementById('thisWeek').textContent = currentTotal.toFixed(1) + 'h';
        document.getElementById('avgDaily').textContent = avgCurrent.toFixed(1) + 'h';
        document.getElementById('currentStreak').textContent = streak;
        
        // Display comparison (not shown but kept for consistency)
        const comparisonEl = document.getElementById('weekComparison');
        if (difference > 0) {
          comparisonEl.textContent = `+${difference.toFixed(1)}h than ${comparisonLabel}`;
          comparisonEl.className = 'stat-comparison positive';
        } else if (difference < 0) {
          comparisonEl.textContent = `${difference.toFixed(1)}h than ${comparisonLabel}`;
          comparisonEl.className = 'stat-comparison negative';
        } else {
          comparisonEl.textContent = `Same as ${comparisonLabel}`;
          comparisonEl.className = 'stat-comparison neutral';
        }
        
        // Display daily average comparison
        const avgComparisonEl = document.getElementById('avgComparison');
        if (avgDifference > 0) {
          avgComparisonEl.textContent = `+${avgDifference.toFixed(1)}h than previous period`;
          avgComparisonEl.className = 'stat-comparison positive';
        } else if (avgDifference < 0) {
          avgComparisonEl.textContent = `${avgDifference.toFixed(1)}h than previous period`;
          avgComparisonEl.className = 'stat-comparison negative';
        } else {
          avgComparisonEl.textContent = 'Same as previous period';
          avgComparisonEl.className = 'stat-comparison neutral';
        }
        
        // Display streak message
        const streakMessageEl = document.getElementById('streakMessage');
        if (streak === 0) {
          streakMessageEl.textContent = 'Start your streak today!';
          streakMessageEl.className = 'stat-comparison neutral';
        } else if (streak >= 1 && streak <= 3) {
          streakMessageEl.textContent = 'Keep it up! 🔥';
          streakMessageEl.className = 'stat-comparison positive';
        } else if (streak >= 4 && streak <= 6) {
          streakMessageEl.textContent = 'You\'re on fire! 🚀';
          streakMessageEl.className = 'stat-comparison positive';
        } else if (streak >= 7) {
          streakMessageEl.textContent = 'Amazing consistency! ⭐';
          streakMessageEl.className = 'stat-comparison positive';
        }
      }

      // Initialize everything on page load
      window.addEventListener('DOMContentLoaded', () => {
        initPeriodTabs();
        calculateStats(currentPeriod);
        initChart(currentPeriod);
        updateChartTitle(currentPeriod);
        updateSubjectBreakdownForPeriod(currentPeriod);
        initHeatmap();
        initDateRangePicker();
      });

      // Period Tabs Functionality
      function initPeriodTabs() {
        const tabs = document.querySelectorAll('.period-tab');
        const customSelector = document.getElementById('customPeriodSelector');
        const applyBtn = document.getElementById('applyCustomPeriod');
        
        tabs.forEach(tab => {
          tab.addEventListener('click', () => {
            // Remove active class from all tabs
            tabs.forEach(t => t.classList.remove('active'));
            
            // Add active class to clicked tab
            tab.classList.add('active');
            
            // Get selected period
            currentPeriod = tab.dataset.period;
            
            // Show/hide custom period selector
            if (currentPeriod === 'custom') {
              customSelector.style.display = 'block';
              // Set default dates (last 7 days)
              const today = new Date();
              const lastWeek = new Date();
              lastWeek.setDate(today.getDate() - 7);
              document.getElementById('customStartDate').valueAsDate = lastWeek;
              document.getElementById('customEndDate').valueAsDate = today;
            } else {
              customSelector.style.display = 'none';
              // Update all visualizations for standard periods
              updateForPeriod(currentPeriod);
            }
          });
        });
        
        // Handle custom period apply button
        if (applyBtn) {
          applyBtn.addEventListener('click', () => {
            applyCustomPeriod();
          });
        }
      }

      // Apply custom period selection
      function applyCustomPeriod() {
        const startDateInput = document.getElementById('customStartDate');
        const endDateInput = document.getElementById('customEndDate');
        
        if (!startDateInput.value || !endDateInput.value) {
          alert('Please select both start and end dates');
          return;
        }
        
        const startDate = new Date(startDateInput.value);
        const endDate = new Date(endDateInput.value);
        
        if (startDate > endDate) {
          alert('Start date must be before end date');
          return;
        }
        
        updateForCustomPeriod(startDate, endDate);
        
        // Update Subject Breakdown for custom period
        const startDateStr = formatDateForInput(startDate);
        const endDateStr = formatDateForInput(endDate);
        
        // Set the values in the date range analysis inputs
        document.getElementById('startDate').value = startDateStr;
        document.getElementById('endDate').value = endDateStr;
        
        // Fetch and display the date range data for custom period only
        fetchDateRangeData(startDateStr, endDateStr);
      }

      // Update visualizations for custom period
      function updateForCustomPeriod(startDate, endDate) {
        calculateStatsForCustomPeriod(startDate, endDate);
        updateChartForCustomPeriod(startDate, endDate);
        updateChartTitle('custom');
      }

      function calculateStatsForCustomPeriod(startDate, endDate) {
        // Calculate total hours for the period
        let totalHours = 0;
        let consecutiveDays = 0;
        let maxStreak = 0;
        let currentStreak = 0;
        const dayCount = Math.ceil((endDate - startDate) / (1000 * 60 * 60 * 24)) + 1;
        
        // Iterate through each day in the period
        let currentDate = new Date(startDate);
        let previousDayHadStudy = false;
        
        while (currentDate <= endDate) {
          const dateStr = currentDate.toISOString().split('T')[0];
          const hours = studyData[dateStr] || 0;
          totalHours += hours;
          
          // Track streak
          if (hours > 0) {
            if (previousDayHadStudy) {
              currentStreak++;
            } else {
              currentStreak = 1;
            }
            previousDayHadStudy = true;
            maxStreak = Math.max(maxStreak, currentStreak);
          } else {
            previousDayHadStudy = false;
            currentStreak = 0;
          }
          
          currentDate.setDate(currentDate.getDate() + 1);
        }
        
        const avgPerDay = totalHours / dayCount;
        
        // Show second stat card for custom period
        document.querySelector('.stat-card:nth-child(2)').style.display = 'block';
        
        // Update stat cards
        document.querySelector('.stat-card:nth-child(1) .stat-label').textContent = 'Total Hours';
        document.querySelector('.stat-card:nth-child(1) .stat-comparison').textContent = 'Selected period';
        document.getElementById('totalHours').textContent = totalHours.toFixed(1) + 'h';
        
        document.querySelector('.stat-card:nth-child(2) .stat-label').textContent = 'Avg Per Day';
        document.getElementById('weekComparison').textContent = `${dayCount} days in period`;
        document.getElementById('weekComparison').className = 'stat-comparison neutral';
        document.getElementById('thisWeek').textContent = avgPerDay.toFixed(2) + 'h';
        
        document.querySelector('.stat-card:nth-child(3) .stat-label').textContent = 'Max Streak';
        document.getElementById('avgComparison').textContent = 'Consecutive study days';
        document.getElementById('avgComparison').className = 'stat-comparison positive';
        document.getElementById('avgDaily').textContent = maxStreak + ' days';
        
        document.querySelector('.stat-card:nth-child(4) .stat-label').textContent = 'Study Days';
        const studyDaysCount = Array.from({length: dayCount}, (_, i) => {
          const d = new Date(startDate);
          d.setDate(d.getDate() + i);
          return studyData[d.toISOString().split('T')[0]] || 0;
        }).filter(h => h > 0).length;
        
        document.getElementById('currentStreak').textContent = studyDaysCount;
        document.getElementById('streakMessage').textContent = `${((studyDaysCount/dayCount)*100).toFixed(0)}% of days`;
        document.getElementById('streakMessage').className = studyDaysCount > dayCount/2 ? 'stat-comparison positive' : 'stat-comparison neutral';
      }

      function updateChartForCustomPeriod(startDate, endDate) {
        const dayCount = Math.ceil((endDate - startDate) / (1000 * 60 * 60 * 24)) + 1;
        const labels = [];
        const data = [];
        const barColors = [];
        
        let currentDate = new Date(startDate);
        
        while (currentDate <= endDate) {
          const dateStr = currentDate.toISOString().split('T')[0];
          const hours = studyData[dateStr] || 0;
          
          labels.push(currentDate.toLocaleDateString('en-US', { 
            month: 'short', 
            day: 'numeric',
            ...(dayCount > 60 ? {} : { weekday: 'short' })
          }));
          
          data.push(hours.toFixed(1));
          
          // Color based on study time
          if (hours > 4) {
            barColors.push('rgba(40, 117, 166, 0.8)');
          } else if (hours > 2) {
            barColors.push('rgba(79, 168, 214, 0.8)');
          } else if (hours > 0) {
            barColors.push('rgba(157, 214, 245, 0.8)');
          } else {
            barColors.push('rgba(200, 200, 200, 0.4)');
          }
          
          currentDate.setDate(currentDate.getDate() + 1);
        }
        
        if (studyChart) {
          studyChart.data.labels = labels;
          studyChart.data.datasets = [{
            label: 'Study Hours',
            data: data,
            backgroundColor: barColors,
            borderColor: barColors.map(color => color.replace('0.8', '1').replace('0.4', '0.8')),
            borderWidth: 2,
            borderRadius: 6,
            barPercentage: 0.9,
            categoryPercentage: 0.8,
          }];
          studyChart.update();
        }
      }

      // Update all data visualizations for the selected period
      function updateForPeriod(period) {
        calculateStats(period);
        updateChart(period);
        updateChartTitle(period);
        updateSubjectBreakdownForPeriod(period);
      }



      function updateSubjectBreakdownForPeriod(period) {
        let startDate, endDate;
        const today = new Date();
        
        console.log('updateSubjectBreakdownForPeriod called with period:', period);
        
        switch(period) {
          case 'day':
            // Current date only
            startDate = new Date(today);
            endDate = new Date(today);
            break;
            
          case 'week':
            // Last 7 days
            endDate = new Date(today);
            startDate = new Date(today);
            startDate.setDate(startDate.getDate() - 6);
            break;
            
          case 'month':
            // Last 30 days
            endDate = new Date(today);
            startDate = new Date(today);
            startDate.setDate(startDate.getDate() - 29);
            break;
            
          case 'year':
            // Last 365 days
            endDate = new Date(today);
            startDate = new Date(today);
            startDate.setDate(startDate.getDate() - 364);
            break;
            
          case 'custom':
            console.log('Skipping subject breakdown update for custom period');
            return; // Don't update for custom period
            
          default:
            return;
        }
        
        const startDateStr = formatDateForInput(startDate);
        const endDateStr = formatDateForInput(endDate);
        
        console.log('Date range:', startDateStr, 'to', endDateStr);
        
        // Set the values in the hidden date inputs
        const startDateInput = document.getElementById('startDate');
        const endDateInput = document.getElementById('endDate');
        
        if (startDateInput && endDateInput) {
          startDateInput.value = startDateStr;
          endDateInput.value = endDateStr;
          console.log('Date inputs updated');
        } else {
          console.error('Date input elements not found!');
        }
        
        // Show loading state
        const resultsContainer = document.getElementById('dateRangeResults');
        const subjectsGrid = document.getElementById('subjectsGrid');
        if (resultsContainer && subjectsGrid) {
          resultsContainer.style.display = 'block';
          subjectsGrid.innerHTML = '<div style="grid-column: 1 / -1; text-align: center; padding: 20px;">Loading...</div>';
        }
        
        // Fetch and display the date range data
        fetchDateRangeData(startDateStr, endDateStr);
      }

      function updateChartTitle(period) {
        const titleEl = document.getElementById('chartSectionTitle');
        if (titleEl) {
          switch(period) {
            case 'day':
              titleEl.textContent = 'Hourly Study Time - Today';
              break;
            case 'week':
              titleEl.textContent = 'Daily Study Time - This Week';
              break;
            case 'month':
              titleEl.textContent = 'Daily Study Time - This Month';
              break;
            case 'year':
              titleEl.textContent = 'Monthly Study Time - This Year';
              break;
            case 'custom':
              titleEl.textContent = 'Study Time for Selected Period';
              break;
          }
        }
      }

      // Date Range Picker Functionality
      let pieChart = null;

      function initDateRangePicker() {
        // Date range is now controlled by the Period tab
        // This function is kept for backward compatibility
        const startDateInput = document.getElementById('startDate');
        const endDateInput = document.getElementById('endDate');

        // Set default dates (last 7 days) - hidden inputs
        const today = new Date();
        const lastWeek = new Date();
        lastWeek.setDate(today.getDate() - 7);

        if (startDateInput) {
          startDateInput.value = formatDateForInput(lastWeek);
        }
        if (endDateInput) {
          endDateInput.value = formatDateForInput(today);
        }
      }

      function formatDateForInput(date) {
        return date.toISOString().split('T')[0];
      }

      async function fetchDateRangeData(startDate, endDate) {
        try {
          console.log('Fetching data for:', startDate, 'to', endDate);
          const response = await fetch(`/api/insights/date-range?startDate=${startDate}&endDate=${endDate}`);
          
          if (!response.ok) {
            const errorText = await response.text();
            console.error('API Error:', response.status, errorText);
            throw new Error(`Failed to fetch study data: ${response.status}`);
          }

          const data = await response.json();
          console.log('Received data:', data);
          displayDateRangeResults(data);
        } catch (error) {
          console.error('Error fetching date range data:', error);
          // Show error in the UI instead of alert
          const resultsContainer = document.getElementById('dateRangeResults');
          const subjectsGrid = document.getElementById('subjectsGrid');
          if (resultsContainer && subjectsGrid) {
            resultsContainer.style.display = 'block';
            subjectsGrid.innerHTML = `
              <div class="no-data-message" style="grid-column: 1 / -1; color: #e74c3c;">
                <div style="font-size: 48px; margin-bottom: 15px;">⚠️</div>
                <p>Failed to load study data</p>
                <p style="font-size: 14px; margin-top: 10px;">${error.message}</p>
              </div>
            `;
          }
        }
      }

      function displayDateRangeResults(data) {
        const resultsContainer = document.getElementById('dateRangeResults');
        const resultsTitle = document.getElementById('resultsTitle');
        const resultsSubtitle = document.getElementById('resultsSubtitle');
        const subjectsGrid = document.getElementById('subjectsGrid');

        // Show results container
        resultsContainer.style.display = 'block';

        // Format dates for display
        const startDate = new Date(data.startDate);
        const endDate = new Date(data.endDate);
        const dateRangeText = `${startDate.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })} - ${endDate.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })}`;

        resultsSubtitle.textContent = dateRangeText;

        // Calculate total time
        const totalSeconds = data.subjects.reduce((sum, subject) => sum + subject.totalTime, 0);
        
        if (totalSeconds === 0 || data.subjects.length === 0) {
          subjectsGrid.innerHTML = `
            <div class="no-data-message" style="grid-column: 1 / -1;">
              <div style="font-size: 48px; margin-bottom: 15px;">📚</div>
              <p>No study sessions found for this date range.</p>
              <p style="font-size: 14px; margin-top: 10px;">Try selecting a different date range or start studying!</p>
            </div>
          `;
          
          // Destroy pie chart if it exists
          if (pieChart) {
            pieChart.destroy();
            pieChart = null;
          }
          return;
        }

        resultsTitle.textContent = `Total: ${formatTime(totalSeconds)}`;

        // Clear previous results
        subjectsGrid.innerHTML = '';

        // Sort subjects by total time (highest first)
        const sortedSubjects = [...data.subjects].sort((a, b) => b.totalTime - a.totalTime);

        // Create subject cards
        sortedSubjects.forEach((subject, index) => {
          if (subject.totalTime > 0) {
            const percentage = ((subject.totalTime / totalSeconds) * 100).toFixed(1);
            const card = document.createElement('div');
            card.className = 'subject-card';
            
            // Different border colors for variety
            const colors = ['#4fa8d6', '#2875a6', '#184e6c', '#9dd6f5', '#5bc0de'];
            card.style.borderLeftColor = colors[index % colors.length];

            card.innerHTML = `
              <div class="subject-card-name">${subject.subjectName}</div>
              <div class="subject-card-time">${formatTime(subject.totalTime)}</div>
              <div class="subject-card-label">${percentage}% of total time</div>
            `;

            subjectsGrid.appendChild(card);
          }
        });

        // Create/update pie chart
        updatePieChart(sortedSubjects.filter(s => s.totalTime > 0));
      }

      function formatTime(seconds) {
        const hours = Math.floor(seconds / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        
        if (hours > 0) {
          return `${hours}h ${minutes}m`;
        }
        return `${minutes}m`;
      }

      function updatePieChart(subjects) {
        const ctx = document.getElementById('subjectPieChart').getContext('2d');
        
        // Destroy previous chart if exists
        if (pieChart) {
          pieChart.destroy();
        }

        const colors = [
          'rgba(79, 168, 214, 0.8)',
          'rgba(40, 117, 166, 0.8)',
          'rgba(24, 78, 108, 0.8)',
          'rgba(157, 214, 245, 0.8)',
          'rgba(91, 192, 222, 0.8)',
          'rgba(102, 187, 225, 0.8)',
          'rgba(58, 146, 194, 0.8)'
        ];

        const borderColors = colors.map(color => color.replace('0.8', '1'));

        pieChart = new Chart(ctx, {
          type: 'pie',
          data: {
            labels: subjects.map(s => s.subjectName),
            datasets: [{
              data: subjects.map(s => (s.totalTime / 3600).toFixed(2)), // Convert to hours
              backgroundColor: colors,
              borderColor: borderColors,
              borderWidth: 2
            }]
          },
          options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
              legend: {
                position: 'bottom',
                labels: {
                  padding: 15,
                  font: {
                    size: 12
                  }
                }
              },
              tooltip: {
                callbacks: {
                  label: function(context) {
                    const label = context.label || '';
                    const value = context.parsed;
                    const total = context.dataset.data.reduce((a, b) => a + b, 0);
                    const percentage = ((value / total) * 100).toFixed(1);
                    return `${label}: ${value}h (${percentage}%)`;
                  }
                }
              }
            }
          }
        });
      }
